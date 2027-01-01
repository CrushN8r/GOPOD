#!/bin/bash
# goverlord/wire_pod_overlay/chipper/gopod_probes/tools/start_bingo_test_from_wirepod_intent_001.sh
# Wire-Pod custom intent START_BINGO_TEST ("system-start bingo-test"): a live run of the Bingo
# test song (goverlord/runtime/songs/01a_brobots_bingo_test) on the golden song engine.
# "system-stop-runs" in the Brobots chat stops it at its next safe spot.
# - Wire-Pod runs intent scripts as root; the run is handed to the user who owns GOPOD so its
#   run log and chat state files stay the operator's own;
# - one run at a time: the engine checks in with Goverlord (Wire-Pod's gopod_session.go);
#   a start while another run is going is refused there, with a Goverlord line.
# Output: /tmp/brobots_bingo_test_live.log
source "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")/../../../../gopod_here.sh"
if [ "$(id -u)" = "0" ]; then
    exec runuser -u "$GOPOD_OWNER" -- "$0" "$@"
fi
export HOME="$GOPOD_OWNER_HOME"
# This machine's own values if set (local_config.sh); otherwise its own Wire-Pod.
[ -f "$HOME/.gopod_alias_lib/local_config.sh" ] && source "$HOME/.gopod_alias_lib/local_config.sh"
export GOPOD_WIREPOD_BASE_URL="${GOPOD_WIREPOD_BASE_URL:-http://127.0.0.1:8080}"
export GOPOD_WIREPOD_BASE_URL
export GOPOD_ALLOW_LIVE_ROBOT_SPEECH=1
# The spoken "system start bingo test" is the run's opening chat bubble, so the song doesn't
# add its own too.
export GOPOD_CHAT_INTRO_SPOKEN=1
# The song by its song_id (knobs.json), wherever its folder is (song_folders_001.py).
export GOPOD_GOLDEN_SONG_ID=brobots_bingo
cd "$GOPOD_REPO_ROOT/goverlord/runtime/songs/tools"
nohup sh -c 'python3 golden_song_runner_001.py < /dev/null > /tmp/brobots_bingo_test_live.log 2>&1' > /dev/null 2>&1 &
