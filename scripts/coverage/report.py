#!/usr/bin/env python3
"""Convert Go coverprofiles into reviewable evidence (JSON, Markdown, terminal).

Go's coverprofile is the source of truth for statement counts. The optional
`go tool cover -func` summary is advisory: it can omit package-level function
literals. Repeated blocks produced by -coverpkg (one copy per test
binary) or by merging unit and integration profiles are counted once.
"""
import argparse
import json
import re
from pathlib import Path
from report_html import func_comparison, render_html

MODES = ('set', 'count', 'atomic')
ATTENTION_PERCENT = 80.0


def parse(profile: str) -> dict:
    lines = profile.splitlines()
    if not lines or not lines[0].startswith('mode: ') or lines[0][6:] not in MODES:
        raise ValueError('expected a Go coverage profile starting with mode:')
    mode = lines[0][6:]
    blocks = {}
    for index, line in enumerate(lines[1:], 2):
        if not line.strip():
            continue
        if line.startswith('mode: '):
            # Concatenated profiles repeat the header; modes must agree.
            if line[6:] != mode:
                raise ValueError(f'mixed coverage modes on line {index}')
            continue
        pieces = line.rsplit(None, 2)
        if len(pieces) != 3:
            raise ValueError(f'malformed coverage block on line {index}')
        location, num, visits = pieces
        try:
            name, ranges = location.rsplit(':', 1)
            if not name or not re.fullmatch(r'\d+\.\d+,\d+\.\d+', ranges):
                raise ValueError()
            statements = int(num)
            count = int(visits)
            if statements < 0 or count < 0:
                raise ValueError()
        except ValueError as exc:
            raise ValueError(f'invalid coverage block on line {index}') from exc
        if location in blocks:
            oldname, oldstatements, oldcount = blocks[location]
            if oldname != name or oldstatements != statements:
                raise ValueError(f'inconsistent repeated coverage block on line {index}')
            blocks[location] = (name, statements, max(count, oldcount))
        else:
            blocks[location] = (name, statements, count)
    files = {}
    for name, statements, count in blocks.values():
        cell = files.setdefault(name, {'statements': 0, 'covered': 0, 'blocks': 0})
        cell['statements'] += statements
        cell['covered'] += statements if count else 0
        cell['blocks'] += 1
    result = [{'file': name, **cell, 'percent': percent(cell['covered'], cell['statements'])}
              for name, cell in sorted(files.items())]
    packages = {}
    for cell in result:
        directory = cell['file'].rsplit('/', 1)[0] if '/' in cell['file'] else '.'
        entry = packages.setdefault(directory, {'statements': 0, 'covered': 0, 'files': 0})
        entry['statements'] += cell['statements']
        entry['covered'] += cell['covered']
        entry['files'] += 1
    covered = sum(item['covered'] for item in result)
    total = sum(item['statements'] for item in result)
    return {
        'schema': 1, 'mode': mode,
        'covered_statements': covered, 'total_statements': total,
        'coverage_percent': percent(covered, total),
        'files': result,
        'packages': [{'package': name, **entry, 'percent': percent(entry['covered'], entry['statements'])}
                     for name, entry in sorted(packages.items())],
        'zero_coverage_files': [cell['file'] for cell in result if cell['statements'] and cell['covered'] == 0],
    }


def percent(covered: int, total: int):
    return round(100 * covered / total, 2) if total else None


FUNC_LINE = re.compile(r'^(?P<location>\S+:\d+):\s+(?P<function>\S+)\s+(?P<percent>\d+(?:\.\d+)?)%$')
TOTAL_LINE = re.compile(r'^total:\s+\(statements\)\s+(?P<percent>\d+(?:\.\d+)?)%$')


def parse_func(text: str) -> tuple:
    """Return (functions, total percent) from `go tool cover -func` output."""
    functions, total = [], None
    for line in text.splitlines():
        line = line.strip()
        if not line:
            continue
        match = TOTAL_LINE.match(line)
        if match:
            total = float(match['percent'])
            continue
        match = FUNC_LINE.match(line)
        if not match:
            raise ValueError(f'unrecognised go tool cover -func line: {line!r}')
        functions.append({'location': match['location'], 'function': match['function'], 'percent': float(match['percent'])})
    if total is None:
        raise ValueError('go tool cover -func output has no total line')
    return functions, total


def cross_check(report: dict, go_total: float) -> bool:
    """Compare the advisory function summary at Go's one-decimal precision."""
    ours = report['coverage_percent']
    if ours is None:
        return go_total == 0.0
    exact = 100 * report['covered_statements'] / report['total_statements']
    return abs(exact - go_total) <= 0.05 + 1e-9


def render(summary: dict) -> str:
    score = fmt(summary['coverage_percent'], 'N/A (no executable statements yet)')
    scope = summary.get('scope', 'root')
    lines = [
        f'# Go statement coverage — {scope} module', '',
        f"**Statement coverage:** {score} ({summary['covered_statements']} / {summary['total_statements']} statements)",
        '',
    ]
    env = summary.get('environment') or {}
    if env:
        lines += ['## Scope and environment', '', '| Item | Value |', '| --- | --- |']
        for key in ('module', 'commit', 'go_version', 'platform', 'mode', 'command', 'generated_at'):
            if env.get(key):
                lines.append(f'| {key.replace("_", " ").capitalize()} | `{escape(str(env[key]))}` |')
        lines.append('')
    suites = summary.get('suites') or {}
    if suites:
        lines += ['## Test suites in this measurement', '', '| Suite | Status |', '| --- | --- |']
        for name, status in suites.items():
            lines.append(f'| {escape(name)} | {escape(status)} |')
        lines.append('')
    baseline = summary.get('baseline')
    lines += ['## Baseline and gate', '']
    if baseline:
        lines.append(f"Measured baseline {fmt(baseline.get('measured_percent'))}; regression floor {fmt(baseline.get('minimum_percent'))}; "
                     f"target {fmt(baseline.get('target_percent'))}.")
    else:
        lines.append('No baseline is established for this scope yet; no regression gate applies. Run the baseline command after review.')
    if summary.get('gate'):
        lines.append(f"Gate result: **{escape(summary['gate'])}**.")
    if summary.get('go_cross_check') is not None:
        lines.append(func_comparison(summary))
    lines += ['', '## Packages', '', '| Package | Covered | Coverage |', '| --- | ---: | ---: |']
    for cell in summary.get('packages', []):
        lines.append(f"| `{escape(cell['package'])}` | {cell['covered']} / {cell['statements']} | {fmt(cell['percent'], 'N/A')} |")
    attention = summary.get('functions_needing_attention') or []
    if attention:
        lines += ['', f'## Functions below {ATTENTION_PERCENT:.0f}%', '', '| Function | Location | Coverage |', '| --- | --- | ---: |']
        for item in attention:
            lines.append(f"| `{escape(item['function'])}` | `{escape(item['location'])}` | {item['percent']:.1f}% |")
    lines += ['', '## Files', '', '| Source file | Covered | Coverage |', '| --- | ---: | ---: |']
    for cell in summary['files']:
        lines.append(f"| `{escape(cell['file'])}` | {cell['covered']} / {cell['statements']} | {fmt(cell['percent'], 'N/A')} |")
    zero = summary.get('zero_coverage_files', [])
    lines += ['', f'**Files with zero coverage:** {len(zero)}.']
    lines += [f'- `{escape(name)}`' for name in zero]
    limitations = summary.get('limitations') or []
    if limitations:
        lines += ['', '## Limitations', '']
        lines += [f'- {escape(item)}' for item in limitations]
    lines += ['', 'Coverage shows which statements ran, not that their behaviour is correct. '
              'Prioritise missing behaviours and failure paths rather than raising the number artificially.', '']
    return '\n'.join(lines)


def fmt(value, missing='—'):
    return f'{value:.2f}%' if isinstance(value, (int, float)) else missing


def escape(value: str) -> str:
    return value.replace('|', r'\|').replace(chr(96), "'").replace('\n', ' ')


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('profile', type=Path)
    parser.add_argument('json_output', type=Path)
    parser.add_argument('markdown_output', type=Path)
    parser.add_argument('--scope', choices=['root', 'workbench'], default='root')
    parser.add_argument('--func', type=Path, help='advisory go tool cover -func output for comparison and function listing')
    parser.add_argument('--baseline', type=Path, help='baseline file to display (the gate is enforced by gate.py)')
    parser.add_argument('--html', type=Path, help='replace this go tool cover HTML file with the self-contained report')
    parser.add_argument('--suite', action='append', default=[], metavar='NAME=STATUS', help='record a suite status')
    parser.add_argument('--limitation', action='append', default=[], help='record a known limitation')
    parser.add_argument('--env', action='append', default=[], metavar='KEY=VALUE', help='record scope/environment facts')
    args = parser.parse_args()
    report = parse(args.profile.read_text(encoding='utf-8'))
    report['scope'] = args.scope
    report['environment'] = dict(item.split('=', 1) for item in args.env)
    report['environment'].setdefault('mode', report['mode'])
    report['suites'] = dict(item.split('=', 1) for item in args.suite)
    report['limitations'] = args.limitation
    if args.func:
        functions, go_total = parse_func(args.func.read_text(encoding='utf-8'))
        report['go_cross_check_agrees'] = cross_check(report, go_total)
        report['go_cross_check'] = go_total
        report['functions_needing_attention'] = sorted(
            (item for item in functions if item['percent'] < ATTENTION_PERCENT),
            key=lambda item: (item['percent'], item['location']))
    if args.baseline and args.baseline.exists():
        report['baseline'] = json.loads(args.baseline.read_text(encoding='utf-8'))
    if args.html:
        if args.html.parent.resolve() != args.json_output.parent.resolve():
            raise ValueError('HTML and JSON reports must share a directory for gate recording')
        page = render_html(report, args.html.read_text(encoding='utf-8'))
        report['html_report'] = args.html.name
        args.html.write_text(page, encoding='utf-8')
    args.json_output.parent.mkdir(parents=True, exist_ok=True)
    args.markdown_output.parent.mkdir(parents=True, exist_ok=True)
    args.json_output.write_text(json.dumps(report, indent=2) + '\n', encoding='utf-8')
    args.markdown_output.write_text(render(report), encoding='utf-8')
    score = fmt(report['coverage_percent'], 'N/A (no executable statements)')
    print(f"{args.scope.capitalize()}-module coverage: {score} "
          f"({report['covered_statements']}/{report['total_statements']} statements, {len(report['files'])} files, "
          f"{len(report['zero_coverage_files'])} with zero coverage)")
    if report.get('go_cross_check_agrees') is False:
        print(func_comparison(report))


if __name__ == '__main__':
    main()
