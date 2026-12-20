#!/bin/bash
# The one blessed path from "edited a file in this overlay folder" to "live
# ./chipper binary updated." Built 2026-08-02 as step 6 of the native-tree
# migration (see tech/WIRED-POD.md, "The rule: stay thin" / "Where this
# stands today"). Replaces the old manual ritual of hand-building to a temp
# path and remembering to swap it in.
#
# What it does NOT do: restart wire-pod.service. Swapping the binary file
# takes effect on the next process start, but firing that restart (`wpr`)
# stays the operator's own action, same standing rule as every rebuild this
# project has done - this script stops one step short of that on purpose.
#
# Usage: ./deploy_overlay_build.sh
#   1. Builds via build_with_overlay.sh to a temp path.
#   2. Sanity-checks the result (file type, non-zero size).
#   3. Backs up the current live binary with a timestamp (never overwritten,
#      never deleted by this script).
#   4. Swaps the new binary into place (`mv`, not `cp` - the live binary may
#      be held open by a running process; `mv` replaces the directory entry
#      without needing to write to a busy inode, same trick used earlier
#      this session).

set -euo pipefail

OVERLAY_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
WIREPOD_DIR="${GOPOD_WIREPOD_DIR:-/home/goverlord/wire-pod}"  # yours: GOPOD_YOURSELF.md, step 6
LIVE_BIN="${WIREPOD_DIR}/chipper/chipper"
TS="$(date +%Y%m%d_%H%M%S)"
TMP_OUT="/tmp/chipper_overlay_deploy_${TS}"
mkdir -p "${OVERLAY_DIR}/chipper_backups"
BACKUP="${OVERLAY_DIR}/chipper_backups/chipper.bak_${TS}_pre_overlay_deploy"  # rollback binaries live here (gitignored), not in ~/wire-pod

# 2026-10-08 (operator: "a correct proper mechanical pipeline ... stop this lazy
# patch work approach"): the Brobots' tests first - including the highlight
# check on every kept reply (TestHighlightCorpus) - and no deploy if one fails.
# -timeout 50m: the whole suite runs past Go's 10-minute default.
STAMPS="${OVERLAY_DIR}/deploy_stamps.sh"
if bash "$STAMPS" same-tests; then
  echo "DEPLOY_STEP tests already passed on exactly these files - skipped"
elif bash "$STAMPS" same-shipped; then
  echo "DEPLOY_STEP tests already passed on this code - only topic folders changed here, and GOPOD checks those as it reads them"
else
echo "DEPLOY_STEP testing the Brobots chat..."
if ! GOPOD_OVERLAY_CHIPPER="${OVERLAY_DIR}/chipper" "${GOPOD_GO:-go}" -C "${WIREPOD_DIR}/chipper" test -count=1 -timeout 50m -tags nolibopusfile \
    -overlay="${OVERLAY_DIR}/overlay.json" ./pkg/wirepod/ttr/ > "/tmp/chipper_overlay_tests_${TS}.log" 2>&1; then
  grep -E "^(--- FAIL|FAIL)|_test.go:" "/tmp/chipper_overlay_tests_${TS}.log" | head -20 >&2
  echo "DEPLOY_FAILED tests failed - nothing deployed (full log: /tmp/chipper_overlay_tests_${TS}.log)" >&2
  exit 1
fi
echo "DEPLOY_STEP tests passed"
bash "$STAMPS" stamp-tests
fi

# Cards, settings and pages are read by the running build: when no code changed, a restart is all
# it takes.
if [ -f "$LIVE_BIN" ] && bash "$STAMPS" same-code; then
  echo "DEPLOY_OK no code changed - cards, settings and pages only, no build needed"
  echo "DEPLOY_REMINDER restart wire-pod.service (wpr) yourself when ready - this script does not restart it"
  exit 0
fi

echo "DEPLOY_STEP building via overlay..."
bash "${OVERLAY_DIR}/build_with_overlay.sh" "$TMP_OUT"

if [ ! -s "$TMP_OUT" ]; then
  echo "DEPLOY_FAILED build output missing or empty: $TMP_OUT" >&2
  exit 1
fi
if ! file "$TMP_OUT" | grep -q "ELF 64-bit"; then
  echo "DEPLOY_FAILED build output isn't an ELF binary: $TMP_OUT" >&2
  exit 1
fi

if [ -f "$LIVE_BIN" ]; then
echo "DEPLOY_STEP backing up live binary -> $BACKUP"
cp -p "$LIVE_BIN" "$BACKUP"
# 2026-11-16 (operator: "clean up stale files ... no archive backup bullshit"):
# one rollback binary only - the one just made; older ones go.
find "${OVERLAY_DIR}/chipper_backups" -maxdepth 1 -type f -name 'chipper.bak_*' ! -path "$BACKUP" -delete
else
  echo "DEPLOY_STEP no Wire-Pod binary yet - nothing to back up"
fi

echo "DEPLOY_STEP swapping new binary into place"
mv "$TMP_OUT" "$LIVE_BIN"
chmod +x "$LIVE_BIN"

bash "$STAMPS" stamp-code
echo "DEPLOY_OK new binary in place at $LIVE_BIN"
echo "DEPLOY_REMINDER restart wire-pod.service (wpr) yourself when ready - this script does not restart it"
