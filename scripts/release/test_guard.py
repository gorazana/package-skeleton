import importlib.util
from pathlib import Path
import tempfile
import unittest

spec = importlib.util.spec_from_file_location('release_guard', Path(__file__).with_name('guard.py'))
guard = importlib.util.module_from_spec(spec)
spec.loader.exec_module(guard)


class VersionGuardTests(unittest.TestCase):
    def test_matching_semantic_import_versions(self):
        for version, module in [('v0.1.0','example.com/acme/parcel'), ('v1.2.3','example.com/acme/parcel'), ('v2.1.0','example.com/acme/parcel/v2'), ('v3.0.0-rc.1','example.com/acme/parcel/v3'), ('v1.0.0','github.com/acme/v2')]:
            self.assertEqual(guard.validate_version(version,module), ('-' in version))

    def test_reject_invalid_or_incompatible_versions(self):
        for version, module in [('1.0.0','example.com/p'), ('v01.0.0','example.com/p'), ('v1.0.0\n','example.com/p'), ('v2.0.0','example.com/p'), ('v1.0.0','example.com/p/v2'), ('v1.0.0-01','example.com/p'), ('v1.0.0;echo unsafe','example.com/p'), ('v1.0.0+metadata','example.com/p')]:
            with self.assertRaises(ValueError, msg=(version,module)):
                guard.validate_version(version,module)

    def test_exact_module_and_release_repository(self):
        guard.validate_repository('github.com/gorazana/media/v2','gorazana/media')
        guard.validate_repository('example.com/acme/media','gorazana/media')
        with self.assertRaises(ValueError):
            guard.validate_repository('github.com/other/media','gorazana/media')

    def test_dependency_replacements_must_not_escape_source(self):
        guard.validate_replacements({'Replace':[{'New':{'Path':'example.com/fork','Version':'v1.0.0'}}]})
        for path in ('../outside','./inside','/tmp/source'):
            with self.assertRaises(ValueError):
                guard.validate_replacements({'Replace':[{'Old':{'Path':'example.com/p'},'New':{'Path':path}}]})

    def test_release_request_strict_shape(self):
        sha='a'*40
        self.assertEqual(guard.validate_request({'version':'v0.1.0','commit':sha,'confirmation':'RELEASE'}),('v0.1.0',sha))
        for request in [{'version':'v0.1.0','commit':sha,'confirmation':'YES'}, {'version':'v0.1.0','commit':'main','confirmation':'RELEASE'}, {'version':'v0.1.0','commit':sha,'confirmation':'RELEASE','command':'oops'}]:
            with self.assertRaises(ValueError):guard.validate_request(request)


if __name__ == '__main__':
    unittest.main()
