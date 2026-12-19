#!/usr/bin/env python3
"""render_badge pins the badge file format: sorted keys, two-space indent, one trailing newline.

The committed site/data/badge-*.json files stay reviewable as diffs only while that format is
fixed, so this test fails on any change to it, and on any change to the key set or schemaVersion.
"""
import importlib.util
import json
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]


def load_sync():
    spec = importlib.util.spec_from_file_location("sync_readme", ROOT / "scripts" / "sync_readme.py")
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


EXPECTED = (
    "{\n"
    '  "color": "00ADD8",\n'
    '  "label": "tests",\n'
    '  "message": "421 passed",\n'
    '  "schemaVersion": 1\n'
    "}\n"
)


def main() -> int:
    sync = load_sync()
    failures = []

    data = sync.build_badge_json("tests", "421 passed", "00ADD8")
    first = sync.render_badge(data)
    second = sync.render_badge(data)
    if first != second:
        failures.append("two renders of one badge differ")

    # The same badge built in another insertion order renders to the same bytes.
    reordered = {"color": "00ADD8", "message": "421 passed", "schemaVersion": 1, "label": "tests"}
    if sync.render_badge(reordered) != first:
        failures.append("insertion order changes the rendered bytes")

    if first != EXPECTED:
        failures.append(f"render is not sorted, two-space indented and newline terminated:\n{first!r}")
    if not first.endswith("}\n") or first.endswith("\n\n"):
        failures.append("render must end with exactly one newline")

    payload = json.loads(first)
    if set(payload) != {"schemaVersion", "label", "message", "color"}:
        failures.append(f"key set is {sorted(payload)}")
    if payload.get("schemaVersion") != 1:
        failures.append(f"schemaVersion is {payload.get('schemaVersion')!r}")
    if (payload["label"], payload["message"], payload["color"]) != ("tests", "421 passed", "00ADD8"):
        failures.append(f"label, message or color changed: {payload}")

    if failures:
        for failure in failures:
            print(f"test_badge_json: {failure}", file=sys.stderr)
        return 1
    print(f"test_badge_json: ok ({len(first.encode())} bytes, identical across renders)")
    return 0


if __name__ == "__main__":
    sys.exit(main())
