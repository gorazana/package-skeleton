#!/usr/bin/env python3
"""Validate a release without changing Git, source files or GitHub state."""
import argparse
import json
import os
from pathlib import Path
import re
import subprocess
import sys

VERSION = re.compile(r'v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(?:-([0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*))?')
SHA = re.compile(r'[0-9a-f]{40}')


def validate_version(version, module):
    match = VERSION.fullmatch(version)
    if not match:
        raise ValueError('Use a canonical vMAJOR.MINOR.PATCH tag, optionally with a prerelease; build metadata is not accepted.')
    if match[4]:
        for identifier in match[4].split('.'):
            if identifier.isdigit() and len(identifier) > 1 and identifier.startswith('0'):
                raise ValueError('Numeric prerelease identifiers cannot contain leading zeros.')
    major = int(match[1])
    parts = module.split('/')
    suffix = re.fullmatch(r'v([2-9][0-9]*|1[0-9]+)', parts[-1])
    # A GitHub repository itself may be named v2. Its version suffix follows it.
    if module.startswith('github.com/') and len(parts) == 3:
        suffix = None
    expected = int(suffix[1]) if suffix else None
    if (expected is not None and expected != major) or (expected is None and major >= 2):
        raise ValueError(f'{version} does not match Go semantic import path {module!r}.')
    return match[4] is not None


def validate_repository(module, repository):
    if not repository:
        return
    if not re.fullmatch(r'[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+', repository):
        raise ValueError('Invalid GitHub repository identifier.')
    if module.startswith('github.com/') and '/'.join(module.split('/')[1:3]) != repository:
        raise ValueError('The canonical Go module does not belong to the release repository.')


def validate_replacements(module):
    for replacement in module.get('Replace') or []:
        if not replacement['New'].get('Version'):
            raise ValueError(f"Root go.mod contains a local replacement for {replacement.get('Old', {}).get('Path', 'a dependency')}; publish a portable module first.")


def validate_request(request):
    if not isinstance(request, dict) or set(request) != {'version', 'commit', 'confirmation'}:
        raise ValueError('Release request must contain only version, commit and confirmation.')
    if request['confirmation'] != 'RELEASE' or not isinstance(request['commit'], str) or not SHA.fullmatch(request['commit']):
        raise ValueError('Release requires RELEASE confirmation and an exact lowercase commit SHA.')
    if not isinstance(request['version'], str) or not VERSION.fullmatch(request['version']):
        raise ValueError('Release request contains an invalid version.')
    return request['version'], request['commit']


def check_package(root):
    for name in ('go.mod', 'README.md', 'LICENSE', 'CHANGELOG.md', 'SECURITY.md', 'package.gorazana.json'):
        path = root / name
        if path.is_symlink() or not path.is_file():
            raise ValueError(f'Missing regular release file: {name}')
    manifest = json.loads((root / 'package.gorazana.json').read_text(encoding='utf-8'))
    module = json.loads(subprocess.check_output([os.environ.get('GO', 'go'), 'mod', 'edit', '-json'], cwd=root, text=True))
    actual = module.get('Module', {}).get('Path', '')
    expected = manifest.get('module')
    if expected == '{{MODULE}}' and (root / 'template.json').is_file():
        expected = json.loads((root / 'template.json').read_text(encoding='utf-8'))['source']['module']
    if not actual or expected != actual or manifest.get('schema') != 1:
        raise ValueError('Package declaration and Go module identity do not match.')
    return actual, module


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--check-package', action='store_true')
    parser.add_argument('--version')
    parser.add_argument('--sha')
    parser.add_argument('--repository', default=os.environ.get('GITHUB_REPOSITORY', ''))
    parser.add_argument('--request', type=Path)
    args = parser.parse_args()
    try:
        if args.request:
            version, sha = validate_request(json.loads(args.request.read_text(encoding='utf-8')))
            print(json.dumps({'version': version, 'sha': sha}))
            return 0
        root = Path.cwd()
        module, parsed = check_package(root)
        result = {'module': module, 'package_valid': True}
        if args.version:
            result['prerelease'] = validate_version(args.version, module)
            validate_repository(module, args.repository)
            validate_replacements(parsed)
            result['version'] = args.version
            if args.sha:
                if not SHA.fullmatch(args.sha):
                    raise ValueError('An exact commit SHA is required.')
                actual_sha = subprocess.check_output(['git', 'rev-parse', 'HEAD'], cwd=root, text=True).strip()
                if actual_sha != args.sha:
                    raise ValueError('Checked-out source differs from the approved release SHA.')
                result['sha'] = actual_sha
        elif not args.check_package:
            raise ValueError('Supply --check-package, --version or --request.')
        print(json.dumps(result, sort_keys=True))
        return 0
    except (ValueError, OSError, KeyError, TypeError, subprocess.CalledProcessError) as exc:
        print(f'release guard: {exc}', file=sys.stderr)
        return 1


if __name__ == '__main__':
    sys.exit(main())
