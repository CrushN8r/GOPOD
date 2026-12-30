#!/bin/bash
# deploy_stamps.sh - what the deploy can skip, by content, not by guess.
#
#   tests  - a fingerprint of every tracked file: the suite already passed on exactly this.
#   code   - a fingerprint of what the build compiles (Go files, the overlay map maker, the build script):
#            unchanged means cards, settings and pages only - the running build reads them, a
#            restart picks them up, no build needed.
#
# Usage:
#   bash deploy_stamps.sh tests|code          print the fingerprint
#   bash deploy_stamps.sh stamp-tests          the suite passed on this tree: remember it
#   bash deploy_stamps.sh stamp-code           this code is the live build: remember it
#   bash deploy_stamps.sh same-tests|same-code exit 0 when the remembered one matches
#   bash deploy_stamps.sh changed              the files changed since the tests last passed, one a line
#                                              (nothing: none; ALL: the code changed, or no pass yet)
#   bash deploy_stamps.sh same-shipped         as same-tests, the topic folders as the repo has them: only
#                                              folders or cards were added, edited or removed here
# GOPOD_STAMP_DIR: where the stamps live (default: chipper_backups next to this script, gitignored).

set -euo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="$(cd "$HERE/../.." && pwd)"
STAMP_DIR="${GOPOD_STAMP_DIR:-$HERE/chipper_backups}"
mkdir -p "$STAMP_DIR"

in_order() { LC_ALL=C sort -k2; } # the files by name

sums() { cd "$REPO" && git ls-files -z | { xargs -0 -r sha256sum 2>/dev/null || true; } | in_order; }

fingerprint() { # $1: tests|code
  cd "$REPO"
  if [ "$1" = code ]; then  # GOPOD's code and build scripts, and Wire-Pod's own version
    { git ls-files -z -- 'goverlord/wire_pod_overlay/*.go' 'goverlord/wire_pod_overlay/overlay_map.sh' \
        'goverlord/wire_pod_overlay/build_with_overlay.sh' | { xargs -0 -r sha256sum 2>/dev/null || true; } | in_order
      git -C "${WIREPOD_DIR:-$HOME/wire-pod}" rev-parse HEAD 2>/dev/null || true; } | sha256sum | cut -d' ' -f1
    return
  fi
  git ls-files -z | { xargs -0 -r sha256sum 2>/dev/null || true; } | in_order | sha256sum | cut -d' ' -f1
}

CARDS=goverlord/wire_pod_overlay/chipper/gopod_probes/topic_clusters/

shipped() { # the tests fingerprint, with the topic folders' files from the repo's last commit
  cd "$REPO"
  local tmp; tmp="$(mktemp -d)"
  git archive HEAD -- "$CARDS" | tar -x -C "$tmp"
  git ls-files -z | while IFS= read -r -d '' f; do
    case "$f" in "$CARDS"*) ;; *) printf '%s\0' "$f" ;; esac
  done | xargs -0 -r sha256sum 2>/dev/null > "$tmp/.sums" || true
  (cd "$tmp" && git -C "$REPO" ls-tree -r -z --name-only HEAD -- "$CARDS" | xargs -0 -r sha256sum 2>/dev/null >> .sums)
  in_order < "$tmp/.sums" | sha256sum | cut -d' ' -f1
  rm -rf "$tmp"
}

case "${1:-}" in
  tests|code) fingerprint "$1" ;;
  stamp-tests) fingerprint tests > "$STAMP_DIR/.tests_passed"; sums > "$STAMP_DIR/.tests_passed_files"
    fingerprint code > "$STAMP_DIR/.tests_passed_code" ;;
  changed)
    if [ ! -f "$STAMP_DIR/.tests_passed_files" ] || [ "$(cat "$STAMP_DIR/.tests_passed_code" 2>/dev/null)" != "$(fingerprint code)" ]; then
      echo ALL
    else
      sums | diff - "$STAMP_DIR/.tests_passed_files" | sed -n 's/^[<>] [0-9a-f]*  //p' | sort -u
    fi ;;
  stamp-code) fingerprint code > "$STAMP_DIR/.code_deployed" ;;
  same-tests) [ -f "$STAMP_DIR/.tests_passed" ] && [ "$(cat "$STAMP_DIR/.tests_passed")" = "$(fingerprint tests)" ] ;;
  same-shipped) [ -f "$STAMP_DIR/.tests_passed" ] && [ "$(cat "$STAMP_DIR/.tests_passed")" = "$(shipped)" ] ;;
  same-code) [ -f "$STAMP_DIR/.code_deployed" ] && [ "$(cat "$STAMP_DIR/.code_deployed")" = "$(fingerprint code)" ] ;;
  *) sed -n '2,19p' "${BASH_SOURCE[0]}"; exit 2 ;;
esac
