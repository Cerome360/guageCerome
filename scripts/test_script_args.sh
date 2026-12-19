#!/usr/bin/env bash
# Pins how the roadmap scripts answer their arguments: the exit code, the first line on stderr
# (or the first line of the table on stdout), and that no invocation fails with 127, a missing
# command. Exit 2 means a usage error and exit 1 an operational failure; CI reads only the code
# and the first stderr line, so both have to name the right thing.
set -uo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
cd "${root}"

missing="$(mktemp -d)/missing-roadmap.md"
failures=0
ran=0

# check <description> <expected exit> <stream: out|err> <grep -E pattern for the first line> <command...>
check() {
  local name="$1" want="$2" stream="$3" pattern="$4"
  shift 4
  local out err code first
  out="$(mktemp)"
  err="$(mktemp)"
  "$@" >"${out}" 2>"${err}"
  code=$?
  if [ "${stream}" = "out" ]; then first="$(head -n 1 "${out}")"; else first="$(head -n 1 "${err}")"; fi
  ran=$((ran + 1))
  if [ "${code}" -eq 127 ]; then
    echo "FAIL ${name}: exit 127 (command not found): ${first}"
    failures=$((failures + 1))
  elif [ "${want}" = "nonzero" ] && [ "${code}" -eq 0 ]; then
    echo "FAIL ${name}: expected a non-zero exit, got 0"
    failures=$((failures + 1))
  elif [ "${want}" != "nonzero" ] && [ "${code}" -ne "${want}" ]; then
    echo "FAIL ${name}: expected exit ${want}, got ${code}: ${first}"
    failures=$((failures + 1))
  elif ! printf '%s\n' "${first}" | grep -Eq -- "${pattern}"; then
    echo "FAIL ${name}: first ${stream} line does not match /${pattern}/: ${first}"
    failures=$((failures + 1))
  else
    echo "ok   ${name}: exit ${code}, ${stream}: ${first}"
  fi
  rm -f "${out}" "${err}"
}

check "roadmap_progress.sh with no arguments prints the table" 0 out '^\| Phase \|' scripts/roadmap_progress.sh
check "roadmap_progress.sh --check on the roadmap" 0 out 'table is current' scripts/roadmap_progress.sh --check ROADMAP.md
check "roadmap_progress.sh --check on a missing file" 1 err 'not found' scripts/roadmap_progress.sh --check "${missing}"
check "roadmap_progress.sh on a missing file" 1 err 'not found' scripts/roadmap_progress.sh "${missing}"
check "roadmap_progress.sh --bogus" 2 err '^usage: ' scripts/roadmap_progress.sh --bogus
check "roadmap_progress.sh --chek (a typo of --check)" 2 err '^usage: ' scripts/roadmap_progress.sh --chek ROADMAP.md
check "roadmap_progress.sh --check --bogus" 2 err '^usage: ' scripts/roadmap_progress.sh --check --bogus
check "check_roadmap_touched.sh --bogus names the ref" nonzero err "'--bogus'" scripts/check_roadmap_touched.sh --bogus

rm -rf "$(dirname "${missing}")"
if [ "${failures}" -ne 0 ]; then
  echo "test_script_args: ${failures} of ${ran} case(s) failed"
  exit 1
fi
echo "test_script_args: all ${ran} cases passed"
