#!/usr/bin/env python3
"""Convert Go's cross-package coverprofile into portable reviewable evidence."""
import argparse
import json
from pathlib import Path


def parse(profile: str) -> dict:
    lines = profile.splitlines()
    if not lines or lines[0] not in ('mode: set', 'mode: count', 'mode: atomic'):
        raise ValueError('expected a Go coverage profile starting with mode:')
    # -coverpkg profiles repeat each source block for multiple test binaries.
    # Aggregate by the block's identity before computing the denominator.
    blocks = {}
    for index, line in enumerate(lines[1:], 2):
        if not line.strip():
            continue
        pieces = line.rsplit(None, 2)
        if len(pieces) != 3:
            raise ValueError(f'malformed coverage block on line {index}')
        location, num, visits = pieces
        try:
            name, ranges = location.rsplit(':', 1)
            if not name or ',' not in ranges or '.' not in ranges:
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
    result = []
    for name, cell in sorted(files.items()):
        total = cell['statements']
        result.append({'file': name, **cell,
                       'percent': round(cell['covered'] * 100 / total, 2) if total else None})
    covered = sum(item['covered'] for item in result)
    total = sum(item['statements'] for item in result)
    return {
        'schema': 1, 'mode': lines[0].split(': ', 1)[1],
        'covered_statements': covered, 'total_statements': total,
        'coverage_percent': round(100 * covered / total, 2) if total else None,
        'files': result,
    }


def render(summary: dict) -> str:
    percent = summary['coverage_percent']
    score = f'{percent:.2f}%' if percent is not None else 'N/A (no executable statements yet)'
    lines = [
        '# Go statement coverage', '',
        f"**Combined {summary.get('scope', 'root')}-module statement coverage:** {score} "
        f"({summary['covered_statements']} / {summary['total_statements']} statements)",
        '',
        '> Root Go module only. Nested workbench/tool modules and build-tagged '
        'integrations require separate verification. Coverage is not proof of correctness.',
        '', '| Source file | Covered | Coverage |', '| --- | ---: | ---: |',
    ]
    for cell in summary['files']:
        percentage = f"{cell['percent']:.2f}%" if cell['percent'] is not None else 'N/A'
        safe_name = cell['file'].replace('|', r'\|').replace(chr(96), "'")
        lines.append(f"| {chr(96)}{safe_name}{chr(96)} | {cell['covered']} / {cell['statements']} | {percentage} |")
    missing = [cell for cell in summary['files'] if cell['statements'] and cell['covered'] == 0]
    lines += ['', f'**Uncovered source files:** {len(missing)}.',
              'Prioritize missing behaviors and failure paths rather than raising coverage artificially.', '']
    return '\n'.join(lines)


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('profile', type=Path)
    parser.add_argument('json_output', type=Path)
    parser.add_argument('markdown_output', type=Path)
    parser.add_argument('--scope', choices=['root', 'workbench'], default='root')
    args = parser.parse_args()
    report = parse(args.profile.read_text(encoding='utf-8'))
    report['scope'] = args.scope
    args.json_output.parent.mkdir(parents=True, exist_ok=True)
    args.markdown_output.parent.mkdir(parents=True, exist_ok=True)
    args.json_output.write_text(json.dumps(report, indent=2) + '\n', encoding='utf-8')
    args.markdown_output.write_text(render(report), encoding='utf-8')
    score = f"{report['coverage_percent']:.2f}%" if report['coverage_percent'] is not None else 'N/A (no executable statements)'
    print(f"{args.scope.capitalize()}-module coverage: {score} across {len(report['files'])} source files")


if __name__ == '__main__':
    main()
