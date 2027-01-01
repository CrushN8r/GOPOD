#!/bin/bash
# goverlord/wire_pod_overlay/chipper/gopod_probes/tools/robots_all_sleep_from_wirepod_intent_001.sh
# Wire-Pod custom intent ROBOTS_ALL_SLEEP ("robots-all-sleep"): every robot to sleep - the alias
# robots-all-sleep (brobots.sh), 3.5 hours unless the alias is given others. Wire-Pod runs intent
# scripts as root; the alias runs as the goverlord user, with his own home.
# Output: /tmp/robots_all_sleep_live.log
source "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")/../../../../gopod_here.sh"
if [ "$(id -u)" = "0" ]; then
    exec runuser -u "$GOPOD_OWNER" -- "$0" "$@"
fi
export HOME="$GOPOD_OWNER_HOME"
nohup bash -c 'source "$HOME/.gopod_alias_lib/brobots.sh" >/dev/null 2>&1; robots-all-sleep' < /dev/null > /tmp/robots_all_sleep_live.log 2>&1 &
