#!/usr/bin/env bash
# Pins what generate_issues.sh --update writes: only issues whose task row moved get a PATCH, a
# hand edit outside the row-derived sections survives, and a rerun with nothing moved writes
# nothing. A gh stub first on PATH stands in for GitHub and records every call; no network.
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
cd "${root}"

work="$(mktemp -d)"
trap 'rm -rf "${work}"' EXIT
mkdir -p "${work}/bin"
cp ROADMAP.md "${work}/ROADMAP.md"

cat >"${work}/bin/gh" <<'STUB'
#!/usr/bin/env bash
# issue list: the seeded issues. api: record the call and the payload. issue create: record it.
set -euo pipefail
case "$1 ${2:-}" in
  "issue list")
    # Like gh, apply --jq when given (raw output), otherwise print the JSON.
    filter=""
    while [ $# -gt 0 ]; do [ "$1" = "--jq" ] && filter="$2"; shift; done
    if [ -n "${filter}" ]; then jq -r "${filter}" "${STUB_ISSUES}"; else cat "${STUB_ISSUES}"; fi
    ;;
  "issue create") echo "create $*" >>"${STUB_LOG}"; echo "https://github.com/posture-sec/guage/issues/9999" ;;
  api*)
    echo "api $*" >>"${STUB_LOG}"
    while [ $# -gt 0 ]; do
      if [ "$1" = "--input" ]; then cp "$2" "${STUB_PAYLOADS}/$(wc -l <"${STUB_LOG}" | tr -d ' ').json"; fi
      shift
    done
    echo '"#1"'
    ;;
  *) echo "gh stub: unexpected call: $*" >&2; exit 3 ;;
esac
STUB
chmod +x "${work}/bin/gh"
export PATH="${work}/bin:${PATH}"
export STUB_ISSUES="${work}/issues.json" STUB_LOG="${work}/calls.log" STUB_PAYLOADS="${work}/payloads"
mkdir -p "${STUB_PAYLOADS}"

failures=0
fail() { echo "FAIL $1"; failures=$((failures + 1)); }
pass() { echo "ok   $1"; }

gen() { scripts/generate_issues.sh --roadmap "${work}/ROADMAP.md" "$@"; }

# The title and labels the generator gives a task, read from its dry run with no issues seeded.
echo '[]' >"${STUB_ISSUES}"
plan="$(gen --phase 4)"
labels_of() { printf '%s\n' "${plan}" | sed -nE "s/^would create $1: .* \[(.*)\]$/\1/p"; }
title_of() { printf '%s\n' "${plan}" | sed -nE "s/^would create $1: (.*) \[.*\]$/\1/p"; }

# Seeds issue #<number> for <task>: its current generated body, optionally edited by <sed expr>.
seed() {
  local id="$1" number="$2" edit="${3:-}"
  local body
  body="$(gen --body-for "${id}")"
  [ -n "${edit}" ] && body="$(printf '%s\n' "${body}" | sed -E "${edit}")"
  jq -n --argjson number "${number}" --arg title "$(title_of "${id}")" --arg body "${body}" \
    --arg labels "$(labels_of "${id}")" \
    '{number: $number, title: $title, body: $body, labels: ($labels | split(",") | map({name: .}))}'
}

hand_edit='s/^## 1 · Why this exists$/## 1 · Why this exists\n\nMaintainer note: keep this paragraph./'
{ seed 4.5 501; seed 4.7 502 "${hand_edit}"; } | jq -s '. + [{number: 503, title: "not a backlog issue", body: "no marker", labels: [{name: "Stellar Wave"}]}]' >"${STUB_ISSUES}"
# A maintainer label on 4.5 is not a reason to rewrite it.
jq '(.[] | select(.number == 501) | .labels) += [{name: "Stellar Wave"}]' "${STUB_ISSUES}" >"${work}/seeded.json"
mv "${work}/seeded.json" "${STUB_ISSUES}"

patches() { grep -c '^api .*--method PATCH' "${STUB_LOG}" 2>/dev/null || true; }

# 1. Nothing moved: no PATCH, both issues counted unchanged.
: >"${STUB_LOG}"
out="$(gen --phase 4 --apply --update)"
[ "$(patches)" = "0" ] && pass "nothing moved: 0 PATCH calls" || fail "nothing moved: $(patches) PATCH calls"
printf '%s\n' "${out}" | grep -qE ' 0 updated, 2 unchanged' && pass "summary counts 2 unchanged" || fail "summary: $(printf '%s\n' "${out}" | tail -1)"

# 2. Move 4.5's row: exactly one PATCH, for #501.
# A new acceptance clause changes section 2; trailing commentary alone would not.
sed -i.bak -E 's/^(- \[ \] \*\*4\.5\*\* .*Done when: [^.]*)\./\1; a clause moved in for the test./' "${work}/ROADMAP.md"
grep -q 'a clause moved in for the test' "${work}/ROADMAP.md" || { echo "test setup: could not move 4.5"; exit 1; }
dry="$(gen --phase 4 --update)"
[ "$(printf '%s\n' "${dry}" | grep -c '^would update')" = "1" ] && printf '%s\n' "${dry}" | grep -q '^would update 4.5: issue #501' \
  && pass "dry run says would update only for 4.5" || fail "dry run: $(printf '%s\n' "${dry}" | grep '^would update' | tr '\n' ';')"
: >"${STUB_LOG}"
gen --phase 4 --apply --update >/dev/null
[ "$(patches)" = "1" ] && pass "one row moved: 1 PATCH call" || fail "one row moved: $(patches) PATCH calls"
grep -q 'repos/posture-sec/guage/issues/501' "${STUB_LOG}" && ! grep -q 'issues/502' "${STUB_LOG}" \
  && pass "the PATCH is for #501, not #502" || fail "PATCH targets: $(grep PATCH "${STUB_LOG}" | tr '\n' ';')"

# 3. The hand edit on the unmoved row survives: #502 was not rewritten.
jq -r '.[] | select(.number == 502) | .body' "${STUB_ISSUES}" | grep -q 'Maintainer note: keep this paragraph.' \
  && ! grep -q 'issues/502' "${STUB_LOG}" && pass "hand edit on 4.7 survives" || fail "hand edit on 4.7 was rewritten"

# 4. Rerun after the PATCH landed: GitHub now holds 4.5's new body, so nothing is written.
payload="$(ls "${STUB_PAYLOADS}"/*.json | tail -1)"
jq --slurpfile p "${payload}" '(.[] | select(.number == 501)) |= (.body = $p[0].body | .title = $p[0].title)' \
  "${STUB_ISSUES}" >"${work}/after.json"
mv "${work}/after.json" "${STUB_ISSUES}"
: >"${STUB_LOG}"
gen --phase 4 --apply --update >/dev/null
[ "$(patches)" = "0" ] && pass "rerun: 0 PATCH calls" || fail "rerun: $(patches) PATCH calls"

if [ "${failures}" -ne 0 ]; then
  echo "test_generate_update: ${failures} case(s) failed"
  exit 1
fi
echo "test_generate_update: all cases passed"
