#!/bin/bash
# test_changed.sh - the Brobots' tests, only what changed since they last passed.
#
#   Go code changed (or never passed here)  -> every test.
#   Only scripts, sounds or other non-card files changed -> the tests that run scripts, the tests that
#     name a changed file, and the real-serial check.
#   Cards, pages or settings changed         -> every test (they are read all over).
#   Nothing changed                          -> nothing to run.
#
# The test program is built once per code version and kept (chipper_backups, gitignored): with the
# code unchanged it is used again, not built again.
#
# Usage: bash test_changed.sh <overlay.json> <log>     exit 0 when the tests pass (and stamps them)
# GOPOD_OVERLAY_CHIPPER: the overlay's chipper folder (default: the one next to this script).
# WIREPOD_DIR (default ~/wire-pod), GOPOD_GO (default go), GOPOD_STAMP_DIR as deploy_stamps.sh.

set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="$(cd "$HERE/../.." && pwd)"
OVERLAY="$1"; LOG="$2"
WIREPOD_DIR="${WIREPOD_DIR:-$HOME/wire-pod}"
GO="${GOPOD_GO:-go}"
export GOPOD_OVERLAY_CHIPPER="${GOPOD_OVERLAY_CHIPPER:-$HERE/chipper}"
STAMP_DIR="${GOPOD_STAMP_DIR:-$HERE/chipper_backups}"
export GOPOD_STAMP_DIR="$STAMP_DIR"
STAMPS="$HERE/deploy_stamps.sh"
TESTS="$GOPOD_OVERLAY_CHIPPER/pkg/wirepod/ttr"

# What changed since the last pass: one file a line ("" when nothing, "ALL" when every test is due).
changed="$(bash "$STAMPS" changed)"
if [ -z "$changed" ]; then
  echo "TESTS_SKIPPED nothing changed since they last passed"
  exit 0
fi

run=""  # empty: every test
if [ "$changed" != ALL ] && ! grep -q -E '\.(go|md|txt|json)$|(^|/)overlay\.json$|build_with_overlay\.sh$' <<< "$changed"; then
  names="TestNoRealESNInRepo"
  # tests that run a script
  names="$names $(awk '/^func Test/ {t=$2; sub(/\(.*/, "", t)} /"python3"|"bash"/ && t {print t}' "$TESTS"/*_test.go)"
  # tests that name a changed file
  while IFS= read -r f; do
    b="$(basename "$f")"
    names="$names $(awk -v b="$b" '/^func Test/ {t=$2; sub(/\(.*/, "", t)} t && index($0, b) {print t}' "$TESTS"/*_test.go)"
  done <<< "$changed"
  run="^($(tr ' ' '\n' <<< "$names" | grep . | sort -u | paste -sd '|'))\$"
  echo "TESTS_SOME only scripts or other files changed: $(tr '|' '\n' <<< "$run" | wc -l) tests"
else
  echo "TESTS_ALL every test"
fi

# The test program: built once per code version.
key="$(bash "$STAMPS" code | cut -c1-16)-$(git -C "$WIREPOD_DIR" rev-parse --short HEAD 2>/dev/null)-$("$GO" env GOVERSION)"
bin="$STAMP_DIR/ttr.test.$key"
if [ ! -x "$bin" ]; then
  rm -f "$STAMP_DIR"/ttr.test.*
  if ! "$GO" -C "$WIREPOD_DIR/chipper" test -c -tags nolibopusfile -overlay="$OVERLAY" -o "$bin" ./pkg/wirepod/ttr/ > "$LOG" 2>&1; then
    rm -f "$bin"; echo "TESTS_FAILED the tests did not build (log: $LOG)"; exit 1
  fi
else
  echo "TESTS_STEP the test program is already built for this code - used again"
fi

cd "$WIREPOD_DIR/chipper/pkg/wirepod/ttr" || exit 1
if "$bin" -test.count=1 -test.timeout=60m ${run:+-test.run="$run"} > "$LOG" 2>&1; then
  bash "$STAMPS" stamp-tests
  echo "TESTS_OK"
else
  echo "TESTS_FAILED (log: $LOG)"; exit 1
fi
