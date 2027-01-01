#!/bin/bash
# test_changed.sh - the Brobots' tests, only what changed since they last passed.
#
#   Go code changed (or never passed here)  -> every test.
#   Only scripts, sounds or other non-card files changed -> the tests that run scripts, the tests that
#     name a changed file, and the real-serial check.
#   A song's own files changed (runtime/songs: its knobs, its story) -> as scripts, plus the tests that
#     read songs: only the song engine and those read them.
#   Cards, pages or settings changed         -> every test (they are read all over).
#   Nothing changed                          -> nothing to run.
#   A slow test (GOPOD_TEST_SLOW_S, 10 s, by its last time) runs only when the code or a file it used
#     changed: with the code as it last passed, a slow test that runs is traced and the files it
#     opened are kept (test_uses.py, by strace). With new code they run as the rest, untraced (a trace
#     slows a test; a skip needs the code unchanged anyway). Without strace, slow tests run as the rest.
#
# The test program is built once per code version and kept (chipper_backups, gitignored): with the
# code unchanged it is used again, not built again. The tests run in small pieces (below).
#
# Usage: bash test_changed.sh <overlay.json> <log>     exit 0 when the tests pass (and stamps them)
# <overlay.json> is written fresh from the folder first (overlay_map.sh).
# GOPOD_OVERLAY_CHIPPER: the overlay's chipper folder (default: the one next to this script).
# WIREPOD_DIR (default ~/wire-pod), GOPOD_GO (default go), GOPOD_STAMP_DIR as deploy_stamps.sh.

set -uo pipefail
export LC_ALL=C  # one sort order for sort, join and comm

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="$(cd "$HERE/../.." && pwd)"
OVERLAY="$1"; LOG="$2"
WIREPOD_DIR="${WIREPOD_DIR:-$HOME/wire-pod}"
GO="${GOPOD_GO:-go}"
export GOPOD_OVERLAY_CHIPPER="${GOPOD_OVERLAY_CHIPPER:-$HERE/chipper}"
STAMP_DIR="${GOPOD_STAMP_DIR:-$HERE/chipper_backups}"
export GOPOD_STAMP_DIR="$STAMP_DIR"
STAMPS="$HERE/deploy_stamps.sh"
WIREPOD_DIR="$WIREPOD_DIR" bash "$HERE/overlay_map.sh" "$OVERLAY" || exit 1
TESTS="$GOPOD_OVERLAY_CHIPPER/pkg/wirepod/ttr"

# What changed since the last pass: one file a line ("" when nothing, "ALL" when every test is due).
changed="$(bash "$STAMPS" changed)"
if [ -z "$changed" ]; then
  echo "TESTS_SKIPPED nothing changed since they last passed"
  exit 0
fi

run=""  # empty: every test
songs_re='^goverlord/runtime/songs/|^goverlord/wire_pod_overlay/chipper/gopod_probes/locks/'  # a song's own files and the locks: read by the song engine and the tests that read songs or name the file
if [ "$changed" != ALL ] && ! grep -v -E "$songs_re" <<< "$changed" | grep -q -E '\.(go|md|txt|json)$|overlay_map\.sh$|build_with_overlay\.sh$'; then
  names="TestNoRealESNInRepo"
  # a song's files changed: the tests that read songs
  if grep -q -E "$songs_re" <<< "$changed"; then
    names="$names $(awk '/^func Test/ {t=$2; sub(/\(.*/, "", t)} /runtime\/songs|"songs"/ && t {print t}' "$TESTS"/*_test.go)"
  fi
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

# In pieces: one piece per test file (its own lane), each its own copy of the test program, at most
# PARALLEL at once, a new one starting only while the Jetson has MIN_FREE_MB free. Each piece is capped
# at PIECE_MEM: a piece that goes over is stopped alone, the Jetson stays up. The quickest pieces go
# first. The tests that change the repo's own files (they call gopodTestChangesRepoFiles) run last,
# one at a time. A test that fails beside others runs again by itself: only failing alone is a failure.
PARALLEL="${GOPOD_TEST_PARALLEL:-2}"
MIN_FREE_MB="${GOPOD_TEST_MIN_FREE_MB:-3000}"
PIECE_MEM="${GOPOD_TEST_PIECE_MEM:-2G}"
TIMES="$STAMP_DIR/.test_seconds"
work="$(mktemp -d)"; trap 'rm -rf "$work"' EXIT
cd "$WIREPOD_DIR/chipper/pkg/wirepod/ttr" || exit 1
"$bin" -test.list '.*' | grep '^Test' > "$work/all"
[ -n "$run" ] && grep -E "$run" "$work/all" > "$work/picked" || cp "$work/all" "$work/picked"
# Slow tests: skipped while the code and every file they used last pass are the same; with the code
# as it last passed, the rest run traced, one a piece, and keep what they used when they pass.
SLOW_S="${GOPOD_TEST_SLOW_S:-10}"
USES="$STAMP_DIR/.test_uses"; mkdir -p "$USES"
code_fp="$(bash "$STAMPS" code)"
: > "$work/slow"
if command -v strace >/dev/null && [ "$code_fp" = "$(cat "$STAMP_DIR/.tests_passed_code" 2>/dev/null)" ]; then
  awk -v s="$SLOW_S" '$2 >= s {print $1}' "$TIMES" 2>/dev/null | sort | join - <(sort "$work/picked") > "$work/slow" || true
fi
: > "$work/slow_skip"
while read -r t; do
  python3 -I "$HERE/test_uses.py" fresh "$USES/$t" "$code_fp" && echo "$t" >> "$work/slow_skip"
done < "$work/slow"
if [ -s "$work/slow_skip" ]; then
  grep -v -x -F -f "$work/slow_skip" "$work/picked" > "$work/picked.left" || true; mv "$work/picked.left" "$work/picked"
  grep -v -x -F -f "$work/slow_skip" "$work/slow" > "$work/slow.left" || true; mv "$work/slow.left" "$work/slow"
  echo "TESTS_STEP slow, nothing they use changed: $(wc -l < "$work/slow_skip") skipped ($(paste -sd ' ' "$work/slow_skip"))"
fi
alone_re="$(awk '/^func Test/ {t=$2; sub(/\(.*/, "", t)} /^\tgopodTestChangesRepoFiles\(t\)/ && t {print t}' "$TESTS"/*_test.go | paste -sd '|')"
[ -n "$alone_re" ] || alone_re='^$'
grep -x -E "$alone_re" "$work/picked" > "$work/alone" || true
mkdir -p "$work/p"
# test -> its file; a piece per file, quickest first by last time
awk 'FNR==1 {f=FILENAME; sub(/.*\//, "", f); sub(/_test\.go$/, "", f)} /^func Test/ {t=$2; sub(/\(.*/, "", t); print t, f}' "$TESTS"/*_test.go |
  sort > "$work/files"
grep -v -x -E "$alone_re" "$work/picked" | sort | join - "$work/files" > "$work/side" || true
cut -d' ' -f1 "$work/side" | sort | comm -23 <(grep -v -x -E "$alone_re" "$work/picked" | sort) - | sed 's/$/ other/' >> "$work/side"
while read -r t f; do grep -q -x -F "$t" "$work/slow" && f="slow_$t"; echo "$t" >> "$work/p/$f"; done < "$work/side"
order="$(for f in "$work"/p/*; do [ -s "$f" ] || continue
  awk -v T="$TIMES" 'BEGIN {while ((getline l < T) > 0) {split(l, a, " "); s[a[1]]=a[2]}} {x += ($1 in s) ? s[$1] : 1} END {printf "%.1f %s\n", x, FILENAME}' "$f"
done | sort -n | cut -d' ' -f2)"
regex() { [ -s "$1" ] && echo "^($(paste -sd '|' "$1"))\$"; }
free_mb() { awk '/^MemAvailable/ {print int($2/1024)}' /proc/meminfo; }
piece() {  # piece <names file> <log>: one copy of the test program, capped; a slow test's piece traced
  local trace=()
  case "$(basename "$1")" in slow_*) trace=(strace -f -qq -y --seccomp-bpf -e trace=openat,open,newfstatat,statx,execve -e signal=none -o "$1.trace") ;; esac
  if command -v systemd-run >/dev/null && systemd-run --user --scope -q true 2>/dev/null; then
    systemd-run --user --scope -q -p MemoryMax="$PIECE_MEM" -p MemorySwapMax=0 \
      env GOMEMLIMIT=1500MiB "${trace[@]}" "$bin" -test.v -test.count=1 -test.timeout=30m -test.run="$(regex "$1")" > "$2" 2>&1
  else
    GOMEMLIMIT=1500MiB "${trace[@]}" "$bin" -test.v -test.count=1 -test.timeout=30m -test.run="$(regex "$1")" > "$2" 2>&1
  fi
  [ $? -eq 137 ] && echo "GOPOD_TEST_PIECE $(basename "$1"): stopped - it went over $PIECE_MEM" >> "$2"
}
# Failed first: the last run's failed tests (STAMP_DIR/.test_failed) go first, by themselves - a
# fail still there stops here, in a minute; all passing, the whole run goes on (a fix can break
# another test, so the full set passes before a stamp).
FAILED_LIST="$STAMP_DIR/.test_failed"
if [ -s "$FAILED_LIST" ]; then
  grep -x -F -f "$FAILED_LIST" "$work/all" > "$work/first" || true
  if [ -s "$work/first" ]; then
    echo "TESTS_STEP failed first: $(wc -l < "$work/first") from the last run"
    piece "$work/first" "$work/first.log" || true
    if grep -q '^--- FAIL\|^FAIL\|GOPOD_TEST_PIECE' "$work/first.log"; then
      cp "$work/first.log" "$LOG"
      sed -n 's/^--- FAIL: \(Test[^ ]*\) .*/\1/p' "$work/first.log" | sort -u > "$FAILED_LIST"
      grep -h -E '^--- FAIL' -A3 "$work/first.log" | head -12
      echo "TESTS_FAILED still failing, the rest not run (log: $LOG)"; exit 1
    fi
    echo "TESTS_STEP failed first: all pass now - the whole run"
  fi
fi
started=$(date +%s); n=0
for f in $order; do
  while [ "$(jobs -rp | wc -l)" -ge "$PARALLEL" ] || { [ "$(jobs -rp | wc -l)" -gt 0 ] && [ "$(free_mb)" -lt "$MIN_FREE_MB" ]; }; do
    sleep 2
  done
  piece "$f" "$f.log" & n=$((n+1))
done
wait
grep -h '^GOPOD_TEST_PIECE' "$work"/p/*.log 2>/dev/null
failed=""
while read -r t; do  # the repo-file tests: last, one at a time
  [ -n "$t" ] || continue
  echo "$t" > "$work/alone_$t"; piece "$work/alone_$t" "$work/alone_$t.log" || true
  grep -q '^--- FAIL\|^FAIL\|GOPOD_TEST_PIECE' "$work/alone_$t.log" && failed=1
done < "$work/alone"
cat "$work"/p/*.log "$work"/alone_*.log > "$LOG" 2>/dev/null
sed -n 's/^--- \(PASS\|FAIL\|SKIP\): \(Test[^ ]*\) .*/\2/p' "$work"/p/*.log 2>/dev/null | sort -u > "$work/ran"
{ sed -n 's/^--- FAIL: \(Test[^ ]*\) .*/\1/p' "$work"/p/*.log 2>/dev/null; cut -d' ' -f1 "$work/side" | sort | comm -23 - "$work/ran"; } |
  sort -u > "$work/again"  # failed beside others, or never reached (a piece stopped short)
if [ -s "$work/again" ]; then
  echo "TESTS_STEP $(wc -l < "$work/again") failed beside others - again, by themselves"
  : > "$work/again.log"
  while read -r t; do
    echo "$t" > "$work/again_$t"; piece "$work/again_$t" "$work/again_$t.log" || true
    cat "$work/again_$t.log" >> "$work/again.log"
    grep -q '^--- FAIL\|^FAIL\|GOPOD_TEST_PIECE' "$work/again_$t.log" && failed=1
  done < "$work/again"
  cat "$work/again.log" >> "$LOG"
fi
# a slow test that passed in its own piece: keep the files it used
for f in "$work"/p/slow_*; do
  [ -f "$f.trace" ] || continue
  t="${f##*/slow_}"
  if grep -q "^--- PASS: $t " "$f.log" && ! grep -q '^--- FAIL\|GOPOD_TEST_PIECE' "$f.log"; then
    python3 -I "$HERE/test_uses.py" record "$f.trace" "$USES/$t" "$code_fp" "$REPO" > /dev/null || rm -f "$USES/$t"
  else
    rm -f "$USES/$t"
  fi
done
# each test's time, for the next balance
{ cat "$TIMES" 2>/dev/null; sed -n 's/^--- \(PASS\|FAIL\): \(Test[^ ]*\) (\([0-9.]*\)s)$/\2 \3/p' "$LOG"; } |
  awk '{t[$1]=$2} END {for (n in t) print n, t[n]}' | sort > "$work/times" && cp "$work/times" "$TIMES"
echo "TESTS_STEP $(wc -l < "$work/picked") tests in $n pieces, $PARALLEL at a time, $(wc -l < "$work/alone") alone - $(( $(date +%s) - started )) s"
sed -n 's/^--- FAIL: \(Test[^ ]*\) .*/\1/p' "$work/again.log" "$work"/alone_*.log 2>/dev/null | sort -u > "$FAILED_LIST"
[ -s "$FAILED_LIST" ] || rm -f "$FAILED_LIST"
if [ -z "$failed" ]; then
  bash "$STAMPS" stamp-tests
  echo "TESTS_OK"
else
  grep -h -E '^--- FAIL' -A3 "$work/again.log" "$work"/alone_*.log 2>/dev/null | head -12
  echo "TESTS_FAILED (log: $LOG)"; exit 1
fi
