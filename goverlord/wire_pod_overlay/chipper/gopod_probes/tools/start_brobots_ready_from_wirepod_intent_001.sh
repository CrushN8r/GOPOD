#!/bin/bash
# goverlord/wire_pod_overlay/chipper/gopod_probes/tools/start_brobots_ready_from_wirepod_intent_001.sh
# Wire-Pod custom intent START_BROBOTS_READY ("system-start brobots-ready"): a live run of the Brobots
# ready move (goverlord/runtime/songs/06_brobots_ready) on the golden song engine. "system-stop-runs" in
# the chat stops it at its next safe spot.
# Same shape as start_bingo_test_from_wirepod_intent_001.sh:
# - Wire-Pod runs intent scripts as root; the run is handed to the goverlord user;
# - one run at a time: the engine checks in with Goverlord (Wire-Pod's gopod_session.go);
#   a start while another run is going is refused there, with a Goverlord line.
# Output: /tmp/brobots_ready_live.log
if [ "$(id -u)" = "0" ]; then
    exec runuser -u goverlord -- "$0" "$@"
fi
# This machine's own values if set (local_config.sh); otherwise its own Wire-Pod.
[ -f /home/goverlord/.gopod_alias_lib/local_config.sh ] && source /home/goverlord/.gopod_alias_lib/local_config.sh
export GOPOD_WIREPOD_BASE_URL="${GOPOD_WIREPOD_BASE_URL:-http://127.0.0.1:8080}"
export GOPOD_WIREPOD_BASE_URL
export GOPOD_ALLOW_LIVE_ROBOT_SPEECH=1
# The spoken "system start brobots ready" is the run's opening chat bubble.
export GOPOD_CHAT_INTRO_SPOKEN=1
# The song by its song_id (knobs.json), wherever its folder is (song_folders_001.py).
export GOPOD_GOLDEN_SONG_ID=brobots_ready
cd /home/goverlord/crushn8r_git/GOPOD/goverlord/runtime/songs/tools
nohup sh -c 'python3 golden_song_runner_001.py < /dev/null > /tmp/brobots_ready_live.log 2>&1' > /dev/null 2>&1 &
