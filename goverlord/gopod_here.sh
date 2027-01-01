# goverlord/gopod_here.sh - sourced by GOPOD's scripts: where this GOPOD is, and whose it is.
# Wire-Pod runs as root, so "home" is the home of the user who owns the GOPOD folder, not root's.
#   GOPOD_REPO_ROOT   this GOPOD folder
#   GOPOD_OWNER       the user who owns it
#   GOPOD_OWNER_HOME  that user's home
GOPOD_REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
GOPOD_OWNER="$(stat -c %U "$GOPOD_REPO_ROOT")"
GOPOD_OWNER_HOME="$(getent passwd "$GOPOD_OWNER" | cut -d: -f6)"
GOPOD_OWNER_HOME="${GOPOD_OWNER_HOME:-$HOME}"
export GOPOD_REPO_ROOT
