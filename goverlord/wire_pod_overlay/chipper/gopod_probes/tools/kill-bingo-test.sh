#!/bin/bash
# goverlord/wire_pod_overlay/chipper/gopod_probes/tools/kill-bingo-test.sh
# Force-stops a Bingo test run (bingo-test-live or "bingo test live") - operator
# 2026-10-01: "kill bingo test". One script, two doors: the kill-bingo-test alias
# (brobots.sh) and the Wire-Pod custom intent KILL_BINGO_TEST ("kill bingo test",
# said to the Brobot that isn't talking).
# 1. stops the song engine;
# 2. turns touch interrupt back on (deletes the song's off file - a killed run
#    never gets to delete it itself);
# 3. hands both Brobots back to Wire-Pod (release behavior control), so neither
#    stays frozen under the song's hold.
# Output: /tmp/kill_bingo_test.log
source "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")/../../../../gopod_here.sh"
if [ "$(id -u)" = "0" ]; then
    exec runuser -u "$GOPOD_OWNER" -- "$0" "$@"
fi
export HOME="$GOPOD_OWNER_HOME"
# This machine's own values if set (local_config.sh); otherwise its own Wire-Pod.
[ -f "$HOME/.gopod_alias_lib/local_config.sh" ] && source "$HOME/.gopod_alias_lib/local_config.sh"
export GOPOD_WIREPOD_BASE_URL="${GOPOD_WIREPOD_BASE_URL:-http://127.0.0.1:8080}"
chipper="$GOPOD_REPO_ROOT/goverlord/wire_pod_overlay/chipper"
settings="$GOPOD_REPO_ROOT/goverlord/wire_pod_overlay/chipper/webroot/gopod_settings"  # the settings folder, read as one
{
    echo "kill-bingo-test $(date '+%F %T')"
    pkill -f golden_song_runner_001.py && echo "song stopped" || echo "no song running"
    off_file=$(python3 -c "import json,glob,sys; m={}; [m.update(json.load(open(f))) for f in sorted(glob.glob(sys.argv[1]+'/*.json'))]; print(m['touch_interrupt']['off_file'])" "$settings")
    rm -f "$chipper/$off_file" && echo "touch interrupt on"
    for serial in "${GOPOD_BROBOT_1_SERIAL:-ESN01}" "${GOPOD_BROBOT_2_SERIAL:-ESN02}"; do
        curl -fsS --max-time 10 -X POST --data-urlencode "serial=$serial" \
            "$GOPOD_WIREPOD_BASE_URL/api-sdk/release_behavior_control" > /dev/null 2>&1 \
            && echo "released $serial" || echo "release failed $serial"
    done
} 2>&1 | tee /tmp/kill_bingo_test.log
