#!/usr/bin/env python3
"""The Horizon fixture README index must match the committed JSON files and its prose counts."""
import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
README = ROOT / "testdata" / "horizon" / "README.md"
FIXTURES = ROOT / "testdata" / "horizon"

ROW = re.compile(r"^\|\s*`([^`]+\.json)`\s*\|\s*([^|]+?)\s*\|")
WORDS = {"zero": 0, "one": 1, "two": 2, "three": 3, "four": 4, "five": 5, "six": 6, "seven": 7, "eight": 8, "nine": 9, "ten": 10, "eleven": 11, "twelve": 12, "thirteen": 13, "fourteen": 14, "fifteen": 15, "sixteen": 16, "seventeen": 17, "eighteen": 18, "nineteen": 19, "twenty": 20}

def number(word: str) -> int:
    word = word.lower()
    return int(word) if word.isdigit() else WORDS[word]

def main() -> int:
    text = README.read_text(encoding="utf-8")
    rows = [ROW.match(line) for line in text.splitlines()]
    rows = [m for m in rows if m]
    names = [m.group(1) for m in rows]
    errors = []
    if len(names) != len(set(names)):
        errors.append(f"duplicate rows: {sorted({n for n in names if names.count(n) > 1})}")
    actual = sorted(p.name for p in FIXTURES.glob("*.json"))
    missing = sorted(set(actual) - set(names))
    extra = sorted(set(names) - set(actual))
    if missing:
        errors.append(f"missing rows: {missing}")
    if extra:
        errors.append(f"extra rows: {extra}")
    kinds = []
    for m in rows:
        kind = m.group(2).strip()
        if kind == "captured" or kind.startswith("captured ("):
            kinds.append("captured")
        elif kind == "built":
            kinds.append("built")
        else:
            errors.append(f"invalid kind for {m.group(1)}: {kind!r}")
    captured, built = kinds.count("captured"), kinds.count("built")
    if captured == 0 or built == 0:
        errors.append("captured and built must both be non-zero")
    prose = re.search(r"all\s+(\w+)\s+files:\s*(\w+)\s+captured.*?and\s+(\w+)\s+built", text, re.I | re.S)
    if not prose:
        errors.append("prose count sentence not found")
    else:
        ptotal, pcaptured, pbuilt = (number(prose.group(i)) for i in (1, 2, 3))
        if ptotal != len(actual):
            errors.append(f"prose total {ptotal} != {len(actual)} fixtures")
        if pcaptured != captured or pbuilt != built:
            errors.append(f"prose split {pcaptured}/{pbuilt} != table {captured}/{built}")
    if errors:
        print("\n".join(errors), file=sys.stderr)
        return 1
    print(f"fixture index OK: {len(actual)} files ({captured} captured, {built} built)")
    return 0

if __name__ == "__main__":
    sys.exit(main())
