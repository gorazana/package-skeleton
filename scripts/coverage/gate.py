#!/usr/bin/env python3
"""Enforce an explicit, reviewed coverage floor for one measurement scope.

A baseline is never inherited: each package establishes its own with
`make coverage-baseline` and commits it for review. Reports from a different
scope, mode or set of suites are refused instead of compared.
"""
import argparse
import json
import math
from pathlib import Path
from report_html import update_gate

DEFAULT_TARGET = 95.0


def number(value) -> bool:
    return type(value) in (float, int) and math.isfinite(value) and 0 <= value <= 100


def verify(baseline: dict, report: dict) -> tuple:
    if baseline.get('schema') != 1 or report.get('schema') != 1:
        return False, 'unsupported coverage baseline/report schema'
    if baseline.get('mode') != report.get('mode'):
        return False, 'coverage modes differ; regenerate the baseline intentionally'
    if baseline.get('scope', 'root') != report.get('scope', 'root'):
        return False, 'coverage scopes differ; regenerate the baseline intentionally'
    measured = (report.get('environment') or {}).get('measurement')
    if baseline.get('measurement') and measured and baseline['measurement'] != measured:
        return False, (f"measurement differs (baseline {baseline['measurement']}, report {measured}); "
                       'compare like with like or regenerate the baseline intentionally')
    floor = baseline.get('minimum_percent')
    actual = report.get('coverage_percent')
    if not number(floor) or not number(actual):
        return False, 'missing or invalid coverage minimum or result (expected 0–100)'
    if actual + 1e-6 < floor:
        return False, f'coverage regression: {actual:.2f}% < required {floor:.2f}%'
    target = baseline.get('target_percent', DEFAULT_TARGET)
    progress = 'target reached' if actual + 1e-6 >= target else f'{target - actual:.2f} points below the {target:.0f}% target'
    return True, f'coverage gate passed: {actual:.2f}% >= required {floor:.2f}% ({progress})'


def make_baseline(report: dict, allowed_drop: float, target: float) -> dict:
    actual = report.get('coverage_percent')
    if not number(actual):
        raise SystemExit('cannot record a baseline: the report has no executable statements or an invalid percentage')
    if not 0 <= allowed_drop <= 10 or not number(target):
        raise SystemExit('invalid allowed drop (0–10) or target (0–100)')
    return {
        'schema': 1, 'mode': report['mode'], 'scope': report.get('scope', 'root'),
        'measurement': (report.get('environment') or {}).get('measurement', 'unit'),
        'measured_percent': actual, 'minimum_percent': round(max(0.0, actual - allowed_drop), 2),
        'allowed_drop_pp': allowed_drop, 'target_percent': target,
        'covered_statements': report.get('covered_statements'), 'total_statements': report.get('total_statements'),
        'go_version': (report.get('environment') or {}).get('go_version'),
        'definition': 'one Go module with -coverpkg=./...; nested modules are separate scopes',
    }


def record(report_path: Path, report: dict, status: str) -> None:
    """Write the gate outcome into the JSON, Markdown and HTML reports."""
    report['gate'] = status
    html_name = report.get('html_report')
    if html_name and Path(html_name).name == html_name:
        html_path = report_path.with_name(html_name)
        if html_path.exists():
            update_gate(html_path, status)
    report_path.write_text(json.dumps(report, indent=2) + '\n', encoding='utf-8')
    markdown = report_path.with_suffix('.md')
    if markdown.exists():
        text = markdown.read_text(encoding='utf-8')
        marker = '## Baseline and gate\n\n'
        if marker in text and 'Gate result:' not in text:
            head, tail = text.split(marker, 1)
            first, rest = tail.split('\n', 1)
            text = f'{head}{marker}{first}\nGate result: **{status}**.\n{rest}'
            markdown.write_text(text, encoding='utf-8')


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('report', type=Path)
    parser.add_argument('--baseline', type=Path, default=Path('.coverage-baseline.json'))
    parser.add_argument('--set-baseline', action='store_true', help='explicitly replace the committed baseline (review the diff)')
    parser.add_argument('--allowed-drop', type=float, default=1.0,
                        help='absolute percentage points permitted below the measured baseline (default 1.0)')
    parser.add_argument('--target', type=float, default=None, help=f'goal shown in reports (default {DEFAULT_TARGET:.0f}, or the existing baseline target)')
    parser.add_argument('--require', action='store_true', help='fail when no baseline is established (release evidence)')
    parser.add_argument('--record', action='store_true', help='write the gate outcome into the report')
    args = parser.parse_args()
    report = json.loads(args.report.read_text(encoding='utf-8'))
    if args.set_baseline:
        target = args.target
        if target is None and args.baseline.exists():
            target = json.loads(args.baseline.read_text(encoding='utf-8')).get('target_percent')
        baseline = make_baseline(report, args.allowed_drop, DEFAULT_TARGET if target is None else target)
        args.baseline.write_text(json.dumps(baseline, indent=2) + '\n', encoding='utf-8')
        print(f"Recorded measured coverage {baseline['measured_percent']:.2f}% and minimum {baseline['minimum_percent']:.2f}% "
              f"in {args.baseline}. Review and commit this file; it is this package's own baseline.")
        return
    if not args.baseline.exists():
        message = (f'NOT RUN: coverage baseline {args.baseline} is not established, so no regression gate applies. '
                   'Inspect the report, then run the baseline command and commit the file.')
        print(message)
        if args.record:
            record(args.report, report, 'not run (no baseline established)')
        if args.require:
            raise SystemExit(1)
        return
    baseline = json.loads(args.baseline.read_text(encoding='utf-8'))
    okay, message = verify(baseline, report)
    print(('PASS: ' if okay else 'FAIL: ') + message)
    if args.record:
        record(args.report, report, ('pass — ' if okay else 'FAIL — ') + message)
    if not okay:
        raise SystemExit(1)


if __name__ == '__main__':
    main()
