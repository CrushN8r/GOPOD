#!/bin/bash
# Builds wire-pod's chipper binary with this folder's Go files, via Go's own
# -overlay build flag - the real ~/wire-pod checkout is never written to.
# The overlay map is made fresh from what's in the folder (overlay_map.sh).
# start.sh, webroot/index.html and root/.gitignore are plain copies, not part
# of `go build`; to take effect they are copied onto ~/wire-pod directly.
#
# Usage: ./build_with_overlay.sh [output_path]
# Default output: /tmp/chipper_overlay_build (never overwrites the live
# ~/wire-pod/chipper/chipper binary - swap that in yourself if you want it
# live, same manual-verify-then-swap discipline as any other rebuild).

set -euo pipefail

OVERLAY_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# Your own machine: set these in the shell instead of editing them here
# (GOPOD_YOURSELF.md, step 6). Unset, they are the author's machine.
WIREPOD_DIR="${GOPOD_WIREPOD_DIR:-/home/goverlord/wire-pod}"
WIREPOD_CHIPPER_DIR="${WIREPOD_DIR}/chipper"
OUT="${1:-/tmp/chipper_overlay_build}"

VOSK_LIB="${GOPOD_VOSK_LIB:-/home/goverlord/.local/lib/python3.10/site-packages/vosk}"
VOSK_INC="${GOPOD_VOSK_INC:-/home/goverlord/go/pkg/mod/github.com/kercre123/vosk-api@v1.0.1/src}"
GO_BIN="${GOPOD_GO:-/usr/local/go/bin/go}"
COMMIT_HASH="${GOPOD_WIREPOD_COMMIT:-$(cd "$WIREPOD_DIR" && git rev-parse --short HEAD)}"
GOTAGS="nolibopusfile"
GOLDFLAGS="-X 'github.com/kercre123/wire-pod/chipper/pkg/vars.CommitSHA=${COMMIT_HASH}'"
# GOPOD 2026-10-02: Wire-Pod reads GOPOD's files only from this overlay's chipper
# folder (pkg/vars/gopod_overlay_root.go).
GOLDFLAGS="${GOLDFLAGS} -X 'github.com/kercre123/wire-pod/chipper/pkg/vars.GOPODOverlayChipperBuild=${OVERLAY_DIR}/chipper'"

WIREPOD_DIR="$WIREPOD_DIR" bash "${OVERLAY_DIR}/overlay_map.sh" "${OVERLAY_DIR}/overlay.json"

cd "$WIREPOD_CHIPPER_DIR"
CGO_ENABLED=1 \
CGO_CFLAGS="-I${VOSK_INC}" \
CGO_CPPFLAGS="-I${VOSK_INC}" \
CGO_LDFLAGS="-L${VOSK_LIB} -lvosk -ldl -lpthread" \
LD_LIBRARY_PATH="${VOSK_LIB}${LD_LIBRARY_PATH:+:$LD_LIBRARY_PATH}" \
"$GO_BIN" build -tags "$GOTAGS" -ldflags="${GOLDFLAGS}" \
  -overlay="${OVERLAY_DIR}/overlay.json" \
  -o "$OUT" cmd/vosk/main.go

echo "OVERLAY_BUILD_OK -> $OUT"
