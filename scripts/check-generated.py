#!/usr/bin/env python3
"""Detect drift even before the orchestrator stages newly generated files."""
import pathlib
import subprocess

ROOT = pathlib.Path(__file__).resolve().parents[1]

def snapshot():
    return {str(p.relative_to(ROOT)): p.read_bytes()
            for folder in ('internal/api/gen', 'web/src/api/gen', 'internal/budget/gen', 'internal/auth/gen', 'web/src/demo')
            for p in (ROOT / folder).rglob('*') if p.is_file()}

before = snapshot()
subprocess.run(['make', 'generate'], cwd=ROOT, check=True)
after = snapshot()
changed = sorted(k for k in before.keys() | after.keys() if before.get(k) != after.get(k))
if changed:
    raise SystemExit('Generated files drifted: ' + ', '.join(changed))
print('Generated files reproduce byte-for-byte.')
