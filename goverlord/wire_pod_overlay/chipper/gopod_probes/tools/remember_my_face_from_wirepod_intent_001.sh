#!/bin/bash
# Wire-Pod custom intent REMEMBER_MY_FACE ("remember my face"): the robot who heard it learns
# the face in front of him under a name (Wire-Pod's own add_face: the app's Meet Victor).
# Arg 1: the robot's serial (!botSerial). Arg 2: the name (set in customIntents.json).
# Output: /tmp/remember_my_face_intent.log
source "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")/../../../../gopod_here.sh"
export HOME="$GOPOD_OWNER_HOME"
[ -f "$HOME/.gopod_alias_lib/local_config.sh" ] && source "$HOME/.gopod_alias_lib/local_config.sh"
export GOPOD_WIREPOD_BASE_URL="${GOPOD_WIREPOD_BASE_URL:-http://127.0.0.1:8080}"
curl -s -X POST "$GOPOD_WIREPOD_BASE_URL/api-sdk/add_face" \
    --data-urlencode "serial=${1:-ESN01}" --data-urlencode "name=${2:-Brobot 0}" \
    > /tmp/remember_my_face_intent.log 2>&1 &
