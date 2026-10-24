"""Exercise the publication shell with a fake GitHub CLI; never uses the network."""
import json
import os
from pathlib import Path
import subprocess
import tempfile
import unittest

ROOT = Path(__file__).resolve().parents[2]

class PublishTests(unittest.TestCase):
    def invoke(self, fail_tag=False, prerelease=False, wrong_head=False):
        with tempfile.TemporaryDirectory() as temporary:
            folder = Path(temporary)
            log = folder / 'calls.jsonl'
            gh = folder / 'gh'
            gh.write_text('#!/usr/bin/env python3\nimport json,os,sys\nwith open(os.environ["CALL_LOG"],"a") as out: out.write(json.dumps(sys.argv[1:])+"\\n")\nif sys.argv[1]=="api" and os.environ.get("FAIL_TAG")=="1": sys.exit(22)\n')
            gh.chmod(0o755)
            git = folder / 'git'
            git.write_text('#!/usr/bin/env python3\nimport os\nprint(os.environ["CHECKOUT_SHA"])\n')
            git.chmod(0o755)
            env = dict(os.environ, PATH=str(folder)+os.pathsep+os.environ['PATH'], CALL_LOG=str(log), FAIL_TAG=str(int(fail_tag)), RELEASE_SHA='a'*40, CHECKOUT_SHA=('b' if wrong_head else 'a')*40, RELEASE_VERSION='v0.3.0-rc.1' if prerelease else 'v0.3.0', PRERELEASE=str(prerelease).lower(), GITHUB_REPOSITORY='gorazana/package-skeleton')
            result = subprocess.run(['bash',str(ROOT/'scripts/release/publish.sh')], cwd=ROOT, env=env, capture_output=True, text=True)
            calls = [json.loads(line) for line in log.read_text().splitlines()] if log.exists() else []
            return result, calls

    def test_claims_exact_new_tag_before_creating_release(self):
        result, calls = self.invoke()
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(len(calls), 2)
        self.assertEqual(calls[0][:3], ['api','--method','POST'])
        self.assertIn('ref=refs/tags/v0.3.0', calls[0])
        self.assertIn('sha='+'a'*40, calls[0])
        self.assertIn('--verify-tag', calls[1])
        self.assertNotIn('--target', calls[1])
        self.assertNotIn('--prerelease', calls[1])

    def test_existing_or_racing_tag_cannot_publish(self):
        result, calls = self.invoke(fail_tag=True)
        self.assertNotEqual(result.returncode, 0)
        self.assertEqual(len(calls), 1, 'Publishing must stop when the new ref cannot be claimed')

    def test_wrong_checkout_never_creates_a_tag(self):
        result, calls = self.invoke(wrong_head=True)
        self.assertNotEqual(result.returncode, 0)
        self.assertEqual(calls, [])

    def test_prerelease_is_explicit(self):
        result, calls = self.invoke(prerelease=True)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn('--prerelease', calls[1])

if __name__ == '__main__':
    unittest.main()
