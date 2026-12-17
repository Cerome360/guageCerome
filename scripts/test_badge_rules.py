#!/usr/bin/env python3
"""Rules badge, registry and site rules page must carry the same rule ids and count."""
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
    rules_source = (ROOT / "internal" / "rules" / "rules.go").read_text(encoding="utf-8")
    registry = re.findall(r'\{ID:\s*"([^"]+)"', rules_source)
    counted = sync.count_rules()
    errors = []
    if len(registry) != counted:
        errors.append(f"registry ids {len(registry)} != count_rules() {counted}")
    badge = json.loads((ROOT / "site" / "data" / "badge-rules.json").read_text(encoding="utf-8"))
    if badge.get("message") != f"{len(registry)} verified":
        errors.append(f"badge message {badge.get('message')!r} != '{len(registry)} verified'")
    if badge.get("label") != "rules":
        errors.append(f"badge label {badge.get('label')!r} != 'rules'")
    if badge.get("schemaVersion") != 1:
        errors.append(f"badge schemaVersion {badge.get('schemaVersion')!r} != 1")
    if badge.get("color") != "8b5cf6":
        errors.append(f"badge color {badge.get('color')!r} != 8b5cf6")
    html = (ROOT / "site" / "rules.html").read_text(encoding="utf-8")
    table = re.search(r'<table class="rule-table">(.*?)</table>', html, re.S)
    if not table:
        errors.append("rules table not found")
        table_ids = []
    else:
        table_ids = re.findall(r"<tr>\s*<td>[^<]+</td>\s*<td>([a-z0-9-]+)</td>", table.group(1))
    articles = re.findall(r'<article class="rule">.*?<h3>([a-z0-9-]+)</h3>', html, re.S)
    reg, tab, art = set(registry), set(table_ids), set(articles)
    if tab != reg:
        errors.append(f"table only: {sorted(reg - tab)}; registry only: {sorted(tab - reg)}")
    if art != reg:
        errors.append(f"articles only: {sorted(art - reg)}; registry only: {sorted(reg - art)}")
    if len(articles) != len(registry) or len(table_ids) != len(registry):
        errors.append(f"counts differ: registry={len(registry)} table={len(table_ids)} articles={len(articles)}")
    if errors:
        print("\n".join(errors), file=sys.stderr)
        return 1
    print(f"badge rules OK: {len(registry)} rules")
    return 0

if __name__ == "__main__":
    sys.exit(main())
