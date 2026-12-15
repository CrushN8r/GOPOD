#!/bin/bash
# Builds the GOPOD core image (gopod-core) from your own clones - nothing is downloaded from GitHub.
#
# Usage: bash goverlord/wire_pod_overlay/docker/build_core.sh
#   GOPOD_WIREPOD_DIR   your Wire-Pod clone, at the commit GOPOD follows (default ~/wire-pod)
#   GOPOD_VOSK_LIB      a folder with libvosk.so and vosk_api.h (default ~/.vosk/libvosk)
# Only tracked files go in (git archive): no runs, backups or local settings.

set -euo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="$(cd "$HERE/../../.." && pwd)"
WIREPOD_DIR="${GOPOD_WIREPOD_DIR:-$HOME/wire-pod}"
VOSK_LIB="${GOPOD_VOSK_LIB:-$HOME/.vosk/libvosk}"
WANT_COMMIT="dc6ae0c"

have="$(git -C "$WIREPOD_DIR" rev-parse --short HEAD)"
if [ "$have" != "$WANT_COMMIT" ]; then
  echo "build_core: $WIREPOD_DIR is at $have - GOPOD follows $WANT_COMMIT (git -C $WIREPOD_DIR checkout $WANT_COMMIT)" >&2
  exit 1
fi
for f in libvosk.so vosk_api.h; do
  [ -f "$VOSK_LIB/$f" ] || { echo "build_core: $VOSK_LIB/$f is missing" >&2; exit 1; }
done

CTX="$(mktemp -d)"
trap 'rm -rf "$CTX"' EXIT
mkdir -p "$CTX/GOPOD" "$CTX/wire-pod" "$CTX/libvosk"
git -C "$REPO" archive HEAD | tar -x -C "$CTX/GOPOD"
git -C "$REPO" ls-files > "$CTX/GOPOD/.gopod_files"  # the cards' file list: no git in the package
git -C "$WIREPOD_DIR" archive HEAD | tar -x -C "$CTX/wire-pod"
cp "$VOSK_LIB/libvosk.so" "$VOSK_LIB/vosk_api.h" "$CTX/libvosk/"
cp "$HERE/Dockerfile" "$CTX/Dockerfile"

docker build -t gopod-core --build-arg WIREPOD_COMMIT="$WANT_COMMIT" "$CTX"
echo "BUILD_CORE_OK gopod-core"
