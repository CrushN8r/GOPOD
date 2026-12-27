#!/bin/bash
# overlay_map.sh - writes Go's -overlay map from what's in this folder, every build and test run:
# every .go file under chipper/ (but gopod_probes/, the probe tools are their own programs) builds
# in place of, or next to, Wire-Pod's file at the same path. An old GOPOD file left in Wire-Pod
# that this folder doesn't have (gopod_*.go) is hidden from the build, and named.
#
# Usage: bash overlay_map.sh [out.json]     default: overlay.json here (gitignored, a work file)
# WIREPOD_DIR (default ~/wire-pod).

set -euo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
OUT="${1:-$HERE/overlay.json}"
WIREPOD_DIR="${WIREPOD_DIR:-${GOPOD_WIREPOD_DIR:-$HOME/wire-pod}}"

python3 -I - "$HERE/chipper" "$WIREPOD_DIR/chipper" "$OUT" <<'PY'
import json, os, sys
mine, theirs, out = sys.argv[1:4]
replace, new = {}, 0
for dp, dn, fn in os.walk(mine):
    dn[:] = sorted(d for d in dn if not (dp == mine and d == "gopod_probes"))
    for f in sorted(fn):
        if f.endswith(".go"):
            rel = os.path.relpath(os.path.join(dp, f), mine)
            replace[os.path.join(theirs, rel)] = os.path.join(dp, f)
            new += not os.path.exists(os.path.join(theirs, rel))
hidden = []
for dp, dn, fn in os.walk(os.path.join(theirs, "pkg")):
    for f in fn:
        p = os.path.join(dp, f)
        if f.startswith("gopod_") and f.endswith(".go") and p not in replace:
            replace[p] = ""
            hidden.append(os.path.relpath(p, theirs))
tmp = out + ".tmp"
with open(tmp, "w") as fh:
    json.dump({"Replace": replace}, fh, indent=2, sort_keys=True)
os.replace(tmp, out)
n = len(replace) - len(hidden)
print(f"OVERLAY_MAP {n} files from the folder ({n - new} in place of Wire-Pod's, {new} GOPOD's own)", file=sys.stderr)
if hidden:
    print("OVERLAY_MAP old GOPOD files left in Wire-Pod, not in this folder - hidden from the build: " + ", ".join(sorted(hidden)), file=sys.stderr)
PY
