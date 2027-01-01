#!/bin/bash
# goverlord/gopod_paths.sh - what GOPOD finds on YOUR machine.
#
# GOPOD works out its own folder and your home folder by itself (gopod_here.sh).
# This lists the folders outside GOPOD that it looks for, and saves where your
# GOPOD is for the terminal aliases (GOPOD_REPO_ROOT in
# ~/.gopod_alias_lib/local_config.sh).
#
# Usage:
#   bash goverlord/gopod_paths.sh            look only
#   bash goverlord/gopod_paths.sh --apply    save where GOPOD is for the aliases
set -euo pipefail
source "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")/gopod_here.sh"
APPLY=0
case "${1:-}" in
  "") ;;
  --apply) APPLY=1 ;;
  -h|--help) sed -n '2,12p' "${BASH_SOURCE[0]}"; exit 0 ;;
  *) echo "gopod_paths: unknown option $1 (try --help)" >&2; exit 2 ;;
esac

echo "GOPOD folder : $GOPOD_REPO_ROOT"
echo "Your home    : $GOPOD_OWNER_HOME"
echo
echo "Folders outside GOPOD that it looks for:"
cd "$GOPOD_REPO_ROOT"
grep -rhoE --include='*.sh' --include='*.json' --include='*.py' '("~|"\$HOME|\$\{HOME\}|Path\.home\(\) / ")/?[A-Za-z0-9._@+-]+(/[A-Za-z0-9._@+-]+){0,4}' goverlord \
  | sed -E 's#^("~|"\$HOME|\$\{HOME\}|Path\.home\(\) / ")/?##; s#^wire-pod/.*#wire-pod#; s#[/.]+$##' \
  | grep -v '^crushn8r_git/GOPOD' | sort -u \
  | while read -r p; do
      if [ -e "$GOPOD_OWNER_HOME/$p" ]; then echo "  ok       ~/$p"; else echo "  MISSING  ~/$p"; fi
    done
echo "  (MISSING is normal on a fresh machine. GOPOD_YOURSELF.md says which ones"
echo "   you need for what, and which are optional.)"
echo

if [ "$APPLY" -ne 1 ]; then
  echo "Nothing saved yet. To save it for the aliases:  bash goverlord/gopod_paths.sh --apply"
  exit 0
fi
CONF="$GOPOD_OWNER_HOME/.gopod_alias_lib/local_config.sh"
mkdir -p "$(dirname "$CONF")"; touch "$CONF"
sed -i '/^\(export \)\?GOPOD_REPO_ROOT=/d' "$CONF"
printf 'export GOPOD_REPO_ROOT=%q\n' "$GOPOD_REPO_ROOT" >> "$CONF"
echo "GOPOD_PATHS_DONE the aliases now use $GOPOD_REPO_ROOT"
echo "Next: GOPOD_YOURSELF.md, step 4."
