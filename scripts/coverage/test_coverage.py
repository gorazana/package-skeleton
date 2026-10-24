import json
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).parent))
from report import cross_check, parse, parse_func, render  # noqa: E402
from gate import make_baseline, record, verify  # noqa: E402

HERE = Path(__file__).parent


class ReportTest(unittest.TestCase):
    def test_instrumented_statements_and_per_file_summary(self):
        data = 'mode: atomic\nexample.org/demo/first.go:2.1,4.3 3 7\nexample.org/demo/first.go:6.1,8.3 2 0\nexample.org/demo/second.go:1.1,2.1 5 0\n'
        result = parse(data)
        self.assertEqual(result['coverage_percent'], 30.0)
        self.assertEqual(result['covered_statements'], 3)
        self.assertEqual(result['total_statements'], 10)
        self.assertEqual(result['files'][0]['percent'], 60.0)
        self.assertEqual(result['zero_coverage_files'], ['example.org/demo/second.go'])
        self.assertIn('Files with zero coverage:** 1', render(result))

    def test_packages_aggregate_their_files(self):
        data = ('mode: set\n'
                'example.org/demo/a/x.go:1.1,2.1 2 1\nexample.org/demo/a/y.go:1.1,2.1 2 0\n'
                'example.org/demo/b/z.go:1.1,2.1 4 1\n')
        packages = {item['package']: item for item in parse(data)['packages']}
        self.assertEqual(packages['example.org/demo/a'], {'package': 'example.org/demo/a', 'statements': 4, 'covered': 2, 'files': 2, 'percent': 50.0})
        self.assertEqual(packages['example.org/demo/b']['percent'], 100.0)

    def test_repeated_coverpkg_blocks_are_merged_like_go_tool_cover(self):
        data = ('mode: atomic\n'
                'example.org/demo/first.go:1.1,3.3 4 0\n'
                'example.org/demo/first.go:4.1,5.1 1 1\n'
                'example.org/demo/first.go:1.1,3.3 4 2\n'
                'example.org/demo/first.go:4.1,5.1 1 0\n')
        result = parse(data)
        self.assertEqual(result['total_statements'], 5)
        self.assertEqual(result['covered_statements'], 5)
        self.assertEqual(result['coverage_percent'], 100.0)
        self.assertEqual(result['files'][0]['blocks'], 2)
        with self.assertRaisesRegex(ValueError, 'inconsistent repeated coverage block'):
            parse(data + 'example.org/demo/first.go:1.1,3.3 3 1\n')

    def test_concatenated_unit_and_integration_profiles_count_blocks_once(self):
        unit = 'mode: atomic\nexample.org/demo/a.go:1.1,2.1 2 0\nexample.org/demo/a.go:3.1,4.1 1 1\n'
        integration = 'mode: atomic\nexample.org/demo/a.go:1.1,2.1 2 5\n'
        result = parse(unit + integration)
        self.assertEqual((result['covered_statements'], result['total_statements']), (3, 3))
        with self.assertRaisesRegex(ValueError, 'mixed coverage modes'):
            parse(unit + 'mode: set\n')

    def test_malformed_empty_and_invalid_blocks_fail_closed(self):
        for data in ('', 'mode: broken\na.go:1.1,2.1 2 0', 'mode: atomic\na.go:1.1,2.1 nope 0', 'mode: set\na.go:1.1,2.1 1 -1',
                     'mode: set\na.go:1.1-2.1 1 1', 'mode: set\na.go 1 1', 'mode: set\n:1.1,2.1 1 1'):
            with self.subTest(data=data), self.assertRaises(ValueError):
                parse(data)

    def test_no_instrumentable_statements_is_not_misreported_as_zero_percent(self):
        for raw in ('mode: atomic\n', 'mode: atomic\na.go:1.1,1.2 0 0\n'):
            result = parse(raw)
            self.assertIsNone(result['coverage_percent'])
            self.assertIn('N/A (no executable statements yet)', render(result))
            self.assertEqual(result['zero_coverage_files'], [])

    def test_windows_paths_and_zero_statement_blocks(self):
        result = parse('mode: set\nC:/code/main.go:1.1,1.2 0 1\nC:/code/main.go:2.1,2.2 1 1\n')
        self.assertEqual(result['coverage_percent'], 100.0)
        self.assertEqual(result['files'][0]['file'], 'C:/code/main.go')

    def test_go_func_output_is_parsed_and_cross_checked(self):
        func = ('example.org/demo/a.go:3:\tRun\t\t50.0%\n'
                'example.org/demo/a.go:9:\tHelper\t\t100.0%\n'
                'total:\t\t\t(statements)\t66.7%\n')
        functions, total = parse_func(func)
        self.assertEqual(total, 66.7)
        self.assertEqual(functions[0], {'location': 'example.org/demo/a.go:3', 'function': 'Run', 'percent': 50.0})
        report = parse('mode: set\nexample.org/demo/a.go:1.1,2.1 2 1\nexample.org/demo/a.go:3.1,4.1 1 0\n')
        cross_check(report, 66.7)
        with self.assertRaisesRegex(ValueError, 'disagrees with go tool cover'):
            cross_check(report, 70.0)
        cross_check(parse('mode: set\n'), 0.0)
        with self.assertRaises(ValueError):
            cross_check(parse('mode: set\n'), 10.0)
        for bad in ('nonsense line\ntotal:\t(statements)\t1.0%\n', 'example.org/a.go:1:\tF\t1.0%\n'):
            with self.subTest(bad=bad), self.assertRaises(ValueError):
                parse_func(bad)

    def test_markdown_states_scope_suites_baseline_and_limitations(self):
        report = parse('mode: atomic\nexample.org/demo/a.go:1.1,2.1 2 1\n')
        report.update(scope='root', environment={'go_version': 'go1.26.0', 'platform': 'linux/amd64', 'measurement': 'unit+integration'},
                      suites={'consumer integration': 'SKIPPED; not included'}, limitations=['Nested modules are separate.'],
                      baseline={'measured_percent': 90.0, 'minimum_percent': 89.0, 'target_percent': 95.0},
                      functions_needing_attention=[{'function': 'Run', 'location': 'a.go:1', 'percent': 10.0}],
                      go_cross_check=100.0)
        text = render(report)
        for want in ('go1.26.0', 'linux/amd64', '| consumer integration | SKIPPED; not included |', 'Nested modules are separate.',
                     'regression floor 89.00%', 'target 95.00%', 'Functions below 80%', '| `Run` |', '(agrees)', '| `example.org/demo` |'):
            self.assertIn(want, text)
        self.assertIn('No baseline is established', render(parse('mode: set\n')))

    def test_markdown_escapes_table_breaking_names(self):
        text = render(parse('mode: set\nexample.org/a|b`c.go:1.1,2.1 1 1\n'))
        self.assertIn(r"example.org/a\|b'c.go", text)


class GateTest(unittest.TestCase):
    base = {'schema': 1, 'mode': 'atomic', 'scope': 'root', 'measurement': 'unit+integration', 'minimum_percent': 71.0, 'target_percent': 95.0}

    def report(self, percent, **extra):
        value = {'schema': 1, 'mode': 'atomic', 'coverage_percent': percent, 'environment': {'measurement': 'unit+integration'}}
        value.update(extra)
        return value

    def test_threshold_and_incompatible_measurements(self):
        self.assertTrue(verify(self.base, self.report(71.0))[0])
        self.assertIn('below the 95% target', verify(self.base, self.report(80.0))[1])
        self.assertIn('target reached', verify(self.base, self.report(96.0))[1])
        self.assertFalse(verify(self.base, self.report(70.99))[0])
        self.assertFalse(verify(self.base, self.report(99.0, mode='count'))[0])
        self.assertFalse(verify(self.base, self.report(99.0, scope='workbench'))[0])
        self.assertFalse(verify(self.base, self.report(99.0, environment={'measurement': 'unit'}))[0])
        for bad in (float('nan'), float('inf'), None, '90', 101, -1):
            self.assertFalse(verify(self.base, self.report(bad))[0], bad)
        self.assertFalse(verify({**self.base, 'schema': 2}, self.report(90.0))[0])

    def test_baseline_is_derived_from_the_package_own_report(self):
        baseline = make_baseline({**self.report(88.456), 'scope': 'root', 'covered_statements': 8, 'total_statements': 9}, 1.0, 95.0)
        self.assertEqual((baseline['measured_percent'], baseline['minimum_percent'], baseline['measurement']), (88.456, 87.46, 'unit+integration'))
        with self.assertRaises(SystemExit):
            make_baseline(self.report(None), 1.0, 95.0)
        with self.assertRaises(SystemExit):
            make_baseline(self.report(50.0), 11.0, 95.0)

    def test_record_annotates_json_and_markdown(self):
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / 'report.json'
            report = parse('mode: set\na.go:1.1,2.1 1 1\n')
            path.write_text(json.dumps(report))
            path.with_suffix('.md').write_text(render(report))
            record(path, report, 'pass — fine')
            self.assertEqual(json.loads(path.read_text())['gate'], 'pass — fine')
            self.assertIn('Gate result: **pass — fine**.', path.with_suffix('.md').read_text())

    def test_command_line_reports_not_run_and_require_fails(self):
        with tempfile.TemporaryDirectory() as directory:
            report = Path(directory) / 'report.json'
            report.write_text(json.dumps({**self.report(80.0), 'scope': 'root'}))
            missing = Path(directory) / 'baseline.json'
            run = lambda *args: subprocess.run([sys.executable, str(HERE / 'gate.py'), str(report), '--baseline', str(missing), *args],
                                               capture_output=True, text=True)
            self.assertIn('NOT RUN', run().stdout)
            self.assertEqual(run().returncode, 0)
            self.assertEqual(run('--require').returncode, 1)
            self.assertEqual(run('--set-baseline').returncode, 0)
            self.assertEqual(json.loads(missing.read_text())['minimum_percent'], 79.0)
            self.assertEqual(run().returncode, 0)
            report.write_text(json.dumps({**self.report(70.0), 'scope': 'root'}))
            failed = run('--record')
            self.assertEqual(failed.returncode, 1)
            self.assertIn('FAIL: coverage regression', failed.stdout)
            self.assertTrue(json.loads(report.read_text())['gate'].startswith('FAIL'))


class ReportCommandTest(unittest.TestCase):
    def test_report_command_writes_all_evidence(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            (root / 'c.out').write_text('mode: atomic\nexample.org/m/a.go:1.1,2.1 3 1\nexample.org/m/a.go:3.1,4.1 1 0\n')
            (root / 'func.txt').write_text('example.org/m/a.go:1:\tF\t\t75.0%\ntotal:\t\t\t(statements)\t75.0%\n')
            result = subprocess.run([sys.executable, str(HERE / 'report.py'), str(root / 'c.out'), str(root / 'r.json'), str(root / 'r.md'),
                                     '--func', str(root / 'func.txt'), '--suite', 'unit=passed; included', '--env', 'go_version=go1.26.0',
                                     '--limitation', 'none'], capture_output=True, text=True)
            self.assertEqual(result.returncode, 0, result.stderr)
            self.assertIn('75.00% (3/4 statements, 1 files, 0 with zero coverage)', result.stdout)
            report = json.loads((root / 'r.json').read_text())
            self.assertEqual(report['go_cross_check'], 75.0)
            self.assertEqual(report['functions_needing_attention'][0]['function'], 'F')
            self.assertIn('| unit | passed; included |', (root / 'r.md').read_text())
            (root / 'func.txt').write_text('total:\t\t\t(statements)\t50.0%\n')
            mismatch = subprocess.run([sys.executable, str(HERE / 'report.py'), str(root / 'c.out'), str(root / 'r.json'), str(root / 'r.md'),
                                       '--func', str(root / 'func.txt')], capture_output=True, text=True)
            self.assertNotEqual(mismatch.returncode, 0)
            self.assertIn('disagrees', mismatch.stderr)


if __name__ == '__main__':
    unittest.main()
