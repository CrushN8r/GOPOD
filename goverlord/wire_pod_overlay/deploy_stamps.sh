#!/bin/bash
# deploy_stamps.sh - what the deploy can skip, by content, not by guess.
#
#   tests  - a fingerprint of every tracked file: the suite already passed on exactly this.
#   code   - a fingerprint of what the build compiles (Go files, overlay.json, the build script):
#            unchanged means cards, settings and pages only - the running build reads them, a
#            restart picks them up, no build needed.
#
# Usage:
#   bash deploy_stamps.sh tests|code          print the fingerprint
#   bash deploy_stamps.sh stamp-tests          the suite passed on this tree: remember it
#   bash deploy_stamps.sh stamp-code           this code is the live build: remember it
#   bash deploy_stamps.sh same-tests|same-code exit 0 when the remembered one matches
# GOPOD_STAMP_DIR: where the stamps live (default: chipper_backups next to this script, gitignored).

set -euo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="$(cd "$HERE/../.." && pwd)"
STAMP_DIR="${GOPOD_STAMP_DIR:-$HERE/chipper_backups}"
mkdir -p "$STAMP_DIR"

fingerprint() { # $1: tests|code
  cd "$REPO"
  if [ "$1" = code ]; then
    git ls-files -z -- 'goverlord/wire_pod_overlay/*.go' 'goverlord/wire_pod_overlay/overlay.json' \
      'goverlord/wire_pod_overlay/build_with_overlay.sh'
  else
    git ls-files -z
  fi | xargs -0 -r sha256sum 2>/dev/null | sha256sum | cut -d' ' -f1
}

case "${1:-}" in
  tests|code) fingerprint "$1" ;;
  stamp-tests) fingerprint tests > "$STAMP_DIR/.tests_passed" ;;
  stamp-code) fingerprint code > "$STAMP_DIR/.code_deployed" ;;
  same-tests) [ -f "$STAMP_DIR/.tests_passed" ] && [ "$(cat "$STAMP_DIR/.tests_passed")" = "$(fingerprint tests)" ] ;;
  same-code) [ -f "$STAMP_DIR/.code_deployed" ] && [ "$(cat "$STAMP_DIR/.code_deployed")" = "$(fingerprint code)" ] ;;
  *) sed -n '2,15p' "${BASH_SOURCE[0]}"; exit 2 ;;
esac
