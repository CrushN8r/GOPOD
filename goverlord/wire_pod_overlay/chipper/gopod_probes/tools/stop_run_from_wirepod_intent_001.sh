#!/bin/bash
# goverlord/wire_pod_overlay/chipper/gopod_probes/tools/stop_run_from_wirepod_intent_001.sh
# Wire-Pod custom intent STOP_RUN ("system stop runs"): hands the spoken words to the Brobots chat
# as a typed line, so a spoken "system stop runs" does what a typed one does - stops a playing
# draft or a running song at its next safe spot (gopod_thanks_close_out.go). Without it,
# Vector hears "stop" and runs his own quiet command (live 2026-10-09 13:44).
# Arg 1: the robot's serial (!botSerial). Output: /tmp/stop_run_intent.log
# This machine's own values if set (local_config.sh); otherwise its own Wire-Pod.
source "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")/../../../../gopod_here.sh"
export HOME="$GOPOD_OWNER_HOME"
[ -f "$HOME/.gopod_alias_lib/local_config.sh" ] && source "$HOME/.gopod_alias_lib/local_config.sh"
export GOPOD_WIREPOD_BASE_URL="${GOPOD_WIREPOD_BASE_URL:-http://127.0.0.1:8080}"
curl -s -X POST "$GOPOD_WIREPOD_BASE_URL/api-sdk/gopod_typed_input" \
    --data-urlencode "voice=1" --data-urlencode "serial=${1:-ESN01}" --data-urlencode "text=system-stop-runs" \
    > /tmp/stop_run_intent.log 2>&1 &
