#!/usr/bin/env python3
"""Manage an explicit coverage floor; never silently impose a template baseline."""
import argparse
import json
from pathlib import Path


def verify(baseline: dict, report: dict) -> tuple[bool, str]:
    if baseline.get('schema') != 1 or report.get('schema') != 1:
        return False, 'unsupported coverage baseline/report schema'
    if baseline.get('mode') != report.get('mode'):
        return False, 'coverage modes differ; regenerate the baseline intentionally'
    if baseline.get('scope', 'root') != report.get('scope', 'root'):
        return False, 'coverage scopes differ; regenerate the baseline intentionally'
    floor = baseline.get('minimum_percent')
    actual = report.get('coverage_percent')
    if type(floor) not in (float, int) or type(actual) not in (float, int):
        return False, 'missing numeric coverage minimum or result'
    if not 0 <= floor <= 100 or not 0 <= actual <= 100:
        return False, 'invalid coverage percentage outside 0–100'
    if actual + 0.000001 < floor:
        return False, f'coverage regression: {actual:.2f}% < required {floor:.2f}%'
    return True, f'coverage gate passed: {actual:.2f}% >= required {floor:.2f}%'


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('report', type=Path)
    parser.add_argument('--baseline', type=Path, default=Path('.coverage-baseline.json'))
    parser.add_argument('--set-baseline', action='store_true', help='explicitly replace the committed baseline')
    parser.add_argument('--allowed-drop', type=float, default=1.0,
                        help='absolute percentage points permitted below the measured baseline (default 1.0)')
    args = parser.parse_args()
    report = json.loads(args.report.read_text(encoding='utf-8'))
    if args.set_baseline:
        actual = report['coverage_percent']
        if type(actual) not in (float, int) or not 0 <= actual <= 100 or not 0 <= args.allowed_drop <= 10:
            raise SystemExit('invalid baseline percentage or allowed drop')
        baseline = {
            'schema': 1, 'mode': report['mode'], 'scope': report.get('scope', 'root'),
            'measured_percent': actual, 'minimum_percent': round(max(0.0, actual - args.allowed_drop), 2),
            'allowed_drop_pp': args.allowed_drop,
            'definition': 'one Go module with -coverpkg=./...; nested modules excluded',
        }
        args.baseline.write_text(json.dumps(baseline, indent=2) + '\n', encoding='utf-8')
        print(f"Recorded measured coverage {actual:.2f}% and minimum {baseline['minimum_percent']:.2f}% in {args.baseline}")
        return
    if not args.baseline.exists():
        print(f'Coverage baseline {args.baseline} not established; report created without a regression gate. Establish and commit a baseline explicitly before enforcing regressions.')
        return
    baseline = json.loads(args.baseline.read_text(encoding='utf-8'))
    okay, message = verify(baseline, report)
    print(message)
    if not okay:
        raise SystemExit(1)


if __name__ == '__main__':
    main()
