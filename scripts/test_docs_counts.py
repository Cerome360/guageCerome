#!/usr/bin/env python3
"""site/rules.html must report the fixture and golden counts it actually has."""
import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
PAGE = ROOT / "site" / "rules.html"
WORDS = {"zero": 0, "one": 1, "two": 2, "three": 3, "four": 4, "five": 5, "six": 6, "seven": 7, "eight": 8, "nine": 9, "ten": 10, "eleven": 11, "twelve": 12, "thirteen": 13, "fourteen": 14, "fifteen": 15, "sixteen": 16, "seventeen": 17, "eighteen": 18, "nineteen": 19, "twenty": 20}

def number(word: str) -> int:
    word = word.lower()
    return int(word) if word.isdigit() else WORDS[word]

def main() -> int:
    html = PAGE.read_text(encoding="utf-8")
    # Strip tags to inspect the sentence a reader sees.
    plain = re.sub(r"<[^>]+>", "", html)
    plain = re.sub(r"\s+", " ", plain)
    match = re.search(
        r"([A-Za-z0-9]+)\s+Horizon fixture files in\s+(?:`?testdata/horizon/`?)\s*\(([A-Za-z0-9]+)\s+captured and\s+([A-Za-z0-9]+)\s+built\).*?([A-Za-z0-9]+)\s+report files under\s+(?:`?testdata/golden/`?)",
        plain,
    )
    if not match:
        print("rules.html fixture/golden count sentence not found", file=sys.stderr)
        return 1
    horizon_doc, captured_doc, built_doc, golden_doc = (number(match.group(i)) for i in range(1, 5))
    horizon_actual = len(list((ROOT / "testdata" / "horizon").glob("*.json")))
    golden_actual = len(list((ROOT / "testdata" / "golden").iterdir()))
    errors = []
    if horizon_doc != horizon_actual:
        errors.append(f"horizon count {horizon_doc} != {horizon_actual}")
    if captured_doc + built_doc != horizon_doc:
        errors.append(f"captured+built {captured_doc}+{built_doc} != horizon {horizon_doc}")
    if captured_doc <= 0 or built_doc <= 0:
        errors.append("captured and built must both be > 0")
    if golden_doc != golden_actual:
        errors.append(f"golden count {golden_doc} != {golden_actual}")
    if errors:
        print("\n".join(errors), file=sys.stderr)
        return 1
    print(f"docs counts OK: {horizon_actual} horizon, {captured_doc} captured, {built_doc} built, {golden_actual} golden")
    return 0

if __name__ == "__main__":
    sys.exit(main())
