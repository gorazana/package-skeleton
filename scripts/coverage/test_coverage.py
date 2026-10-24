import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).parent))
from report import parse, render
from gate import verify


class ReportTest(unittest.TestCase):
    def test_instrumented_statements_and_per_file_summary(self):
        data = 'mode: atomic\nexample.org/demo/first.go:2.1,4.3 3 7\nexample.org/demo/first.go:6.1,8.3 2 0\nexample.org/demo/second.go:1.1,2.1 5 0\n'
        result = parse(data)
        self.assertEqual(result['coverage_percent'], 30.0)
        self.assertEqual(result['covered_statements'], 3)
        self.assertEqual(result['total_statements'], 10)
        self.assertEqual(result['files'][0]['percent'], 60.0)
        self.assertIn('Uncovered source files:** 1', render(result))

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

    def test_malformed_empty_and_invalid_blocks_fail_closed(self):
        for data in ('', 'mode: broken\na.go:1.1,2.1 2 0', 'mode: atomic\na.go:1.1,2.1 nope 0', 'mode: set\na.go:1.1,2.1 1 -1'):
            with self.subTest(data=data), self.assertRaises(ValueError):
                parse(data)

    def test_no_instrumentable_statements_is_not_misreported_as_zero_percent(self):
        for raw in ('mode: atomic\n', 'mode: atomic\na.go:1.1,1.2 0 0\n'):
            result = parse(raw)
            self.assertIsNone(result['coverage_percent'])
            self.assertIn('N/A (no executable statements yet)', render(result))

    def test_windows_paths_and_zero_statement_blocks(self):
        result = parse('mode: set\nC:/code/main.go:1.1,1.2 0 1\nC:/code/main.go:2.1,2.2 1 1\n')
        self.assertEqual(result['coverage_percent'], 100.0)
        self.assertEqual(result['files'][0]['file'], 'C:/code/main.go')


class GateTest(unittest.TestCase):
    def test_threshold_and_mode_mismatch(self):
        baseline = {'schema': 1, 'mode': 'atomic', 'scope': 'root', 'minimum_percent': 71.0}
        self.assertTrue(verify(baseline, {'schema':1, 'mode':'atomic', 'coverage_percent':71.0})[0])
        self.assertFalse(verify(baseline, {'schema':1, 'mode':'atomic', 'coverage_percent':70.99})[0])
        self.assertFalse(verify(baseline, {'schema':1, 'mode':'count', 'coverage_percent':99.0})[0])
        self.assertFalse(verify(baseline, {'schema':1, 'mode':'atomic', 'scope': 'workbench', 'coverage_percent':99.0})[0])
        self.assertFalse(verify(baseline, {'schema':1, 'mode':'atomic', 'coverage_percent':float('nan')})[0])


if __name__ == '__main__':
    unittest.main()
