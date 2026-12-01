#!/usr/bin/env python3
"""Rebuild deterministic third-party notices after npm ci + go mod download."""
import json
import pathlib
import subprocess

ROOT = pathlib.Path(__file__).resolve().parents[1]
allowed = {'MIT', 'Apache-2.0', 'ISC', 'BSD-2-Clause', 'BSD-3-Clause', '0BSD', 'BlueOak-1.0.0', 'MPL-2.0', 'Python-2.0', '(MIT OR CC0-1.0)', '(MIT OR Apache-2.0)', "Standard 'no charge' license: https://gsap.com/standard-license."}
records, notices = [], []
goroot = subprocess.check_output(['go', 'env', 'GOROOT'], text=True).strip()
notices.append('Go standard library\n' + (pathlib.Path(goroot) / 'LICENSE').read_text())
for package_root in (ROOT / 'web', ROOT / 'tools/openapi'):
    lock = json.loads((package_root / 'package-lock.json').read_text())
    for relative in sorted(lock['packages']):
        if not relative:
            continue
        directory = package_root / relative
        manifest = directory / 'package.json'
        if not manifest.exists():
            if not lock['packages'][relative].get('optional', False):
                raise SystemExit(f'Missing installed package: {relative}; run npm ci first')
            continue  # Other-platform optional binaries.
        package = json.loads(manifest.read_text())
        license_id = package.get('license', '')
        if isinstance(license_id, dict):
            license_id = license_id.get('type', '')
        if license_id not in allowed:
            raise SystemExit(f'Unreviewed license: {relative}: {license_id}')
        title = f"{package['name']}@{package['version']} ({license_id})"
        records.append(title)
        texts = [p for p in directory.iterdir() if p.is_file() and p.name.lower().startswith(('license', 'licence', 'notice', 'copying'))]
        notices.append(title + '\n' + '\n'.join(p.read_text(errors='replace') for p in sorted(texts)))
seen = set()
for directory, target in ((ROOT, './...'), (ROOT / 'tools/codegen', 'github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen'), (ROOT / 'tools/sqlc', 'github.com/sqlc-dev/sqlc/cmd/sqlc'), (ROOT / 'tools/qr', '.')):
    raw = subprocess.check_output(['go', 'list', '-deps', '-json', target], cwd=directory, text=True)
    decoder = json.JSONDecoder()
    while raw.strip():
        data, end = decoder.raw_decode(raw.lstrip())
        raw = raw.lstrip()[end:]
        data = data.get('Module')
        if not data or data.get('Main') or (data['Path'], data['Version']) in seen:
            continue
        seen.add((data['Path'], data['Version']))
        directory = pathlib.Path(data['Dir'])
        title = f"{data['Path']}@{data['Version']}"
        texts = [p for p in directory.iterdir() if p.is_file() and p.name.lower().startswith(('license', 'licence', 'notice', 'copying'))]
        if not texts:
            raise SystemExit(f'Missing Go license: {title}')
        records.append(title)
        source = ''
        if data['Path'].startswith('github.com/riverqueue/river'):
            source = ('\nUnmodified River source (MPL-2.0), including submodules: '
                      'https://github.com/riverqueue/river/tree/v0.51.2\n'
                      'Source archive: https://github.com/riverqueue/river/archive/refs/tags/v0.51.2.tar.gz\n')
        notices.append(title + source + '\n' + '\n'.join(p.read_text(errors='replace') for p in sorted(texts)))
(ROOT / 'docs/licenses/inventory.txt').write_text('\n'.join(records) + '\n')
# Normalize trailing whitespace from upstream texts without changing their wording.
notice_text = 'Third-party notices. Application remains proprietary.\n\n' + '\n\n'.join(notices)
(ROOT / 'docs/licenses/THIRD_PARTY_NOTICES.txt').write_text('\n'.join(line.rstrip() for line in notice_text.split('\n')))
print(f'Reviewed {len(records)} dependency license records')
