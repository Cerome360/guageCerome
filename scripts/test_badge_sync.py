#!/usr/bin/env python3
"""README test count and site/data/badge-tests.json must equal count_tests()."""
import importlib.util
import json
import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]

def load_sync():
    spec = importlib.util.spec_from_file_location("sync_readme", ROOT / "scripts" / "sync_readme.py")
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module

def main() -> int:
    sync = load_sync()
    counted = sync.count_tests()
    readme = (ROOT / "README.md").read_text(encoding="utf-8")
    block = re.search(r"<!-- METRICS:START -->(.*?)<!-- METRICS:END -->", readme, re.S)
    if not block:
        print("README METRICS block missing", file=sys.stderr)
        return 1
    row = re.search(r"\|\s*Unit & Integration Tests\s*\|\s*\*\*(\d+)\s+passing\*\*", block.group(1))
    if not row:
        print("README test count row missing", file=sys.stderr)
        return 1
    readme_count = int(row.group(1))
    badge = json.loads((ROOT / "site" / "data" / "badge-tests.json").read_text(encoding="utf-8"))
    errors = []
    if badge.get("message") != f"{counted} passed":
        errors.append(f"badge message {badge.get('message')!r} != '{counted} passed'")
    if badge.get("label") != "tests":
        errors.append(f"badge label {badge.get('label')!r} != 'tests'")
    if badge.get("schemaVersion") != 1:
        errors.append(f"badge schemaVersion {badge.get('schemaVersion')!r} != 1")
    if badge.get("color") != "00ADD8":
        errors.append(f"badge color {badge.get('color')!r} != 00ADD8")
    if readme_count != counted:
        errors.append(f"README count {readme_count} != {counted}")
    if errors:
        print("\n".join(errors), file=sys.stderr)
        return 1
    print(f"badge tests OK: {counted} tests")
    return 0

if __name__ == "__main__":
    sys.exit(main())
