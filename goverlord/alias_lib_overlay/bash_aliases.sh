# GOPOD's terminal aliases load from here. Each one's card: alias_play_studio/ in the GOPOD repo.
for f in \
  "$HOME/.gopod_alias_lib/brobots.sh"
do
  [ -f "$f" ] && . "$f"
done

unalias wpr 2>/dev/null
_wpr_check() {
  python3 -c "
import importlib.util
import os
os.environ['GOPOD_RESTART_WIREPOD_BEFORE_RUN'] = '1'
spec = importlib.util.spec_from_file_location('run_section1_full_live_001', '$_GOPOD_NOTE_RUNNER_PATH')
mod = importlib.util.module_from_spec(spec)
spec.loader.exec_module(mod)
result = mod.restart_wirepod_preflight(True)
print(f'WPR_RESULT status={result.get(\"status\", \"UNKNOWN\")} service_state={result.get(\"service_state\")} http_ready={result.get(\"http_ready\")}')
"
  echo "wire-pod checked $(date '+%F %T')"
}
_wpr_force() {
  if [ -f ~/.gopod_host ]; then echo "the show runs on the $(cat ~/.gopod_host) - gohost jetson brings it back here"; return 1; fi
  echo "WPR_FORCE_RESTART requesting sudo..."
  sudo -k
  sudo systemctl restart wire-pod
  sleep 2
  echo '{"expanded":false,"run_active":false}' > /home/goverlord/crushn8r_git/GOPOD/goverlord/wire_pod_overlay/chipper/webroot/gopod_rich_display_ui_state.json 2>/dev/null
  echo "WPR_RESULT status=FORCED"
  echo "wire-pod restarted $(date '+%F %T')"
}

# wpr - restart Wire-Pod: 1 (only if unhealthy) | 2 (forced); sets the speakers and USB mic first
wpr() {
  local mode="$1"
  if [ -z "$mode" ] && [ -t 0 ]; then
    read -p "wpr - [1] restart check (default, skips if already healthy)  [2] forced restart (sudo password every time): " choice
    case "$choice" in
      2) mode="force" ;;
      *) mode="check" ;;
    esac
  fi
  case "$mode" in
    ""|check|1|force|2) declare -F _gopod_set_audio_routing >/dev/null && _gopod_set_audio_routing ;;
  esac
  case "$mode" in
    ""|check|1) _wpr_check ;;
    force|2) _wpr_force ;;
    *)
      echo "WPR_USAGE wpr [1|2] - 1: restart check (skips if already healthy), 2: forced restart (sudo, every time). No argument at a terminal asks which; no argument in a script runs the check."
      ;;
  esac
}

_wps_check() {
  if [ -f ~/.gopod_host ]; then echo "the show runs on the $(cat ~/.gopod_host) - gohost jetson brings it back here"; return 1; fi
  python3 -c "
import importlib.util
import os
os.environ['GOPOD_RESTART_WIREPOD_BEFORE_RUN'] = '1'
spec = importlib.util.spec_from_file_location('run_section1_full_live_001', '$_GOPOD_NOTE_RUNNER_PATH')
mod = importlib.util.module_from_spec(spec)
spec.loader.exec_module(mod)
result = mod.start_wirepod_preflight(True)
print(f'WPS_RESULT status={result.get(\"status\", \"UNKNOWN\")} service_state={result.get(\"service_state\")} http_ready={result.get(\"http_ready\")}')
"
}

# wps - start Wire-Pod
wps() {
  _wps_check
}

# wpq - stop Wire-Pod
wpq() {
  echo "WPQ_STOP -> sudo systemctl stop wire-pod"
  sudo systemctl stop wire-pod
  local state="unknown"
  for _try in 1 2 3 4 5; do
    sleep 1
    state="$(systemctl is-active wire-pod 2>/dev/null)"
    if [ "$state" != "active" ]; then
      break
    fi
  done
  echo "WPQ_RESULT status=STOPPED service_state=$state"
}

# wpu - update Wire-Pod from upstream (resets ~/wire-pod to plain Wire-Pod - deploy after)
wpu() {
  sudo systemctl stop wire-pod
  ( cd /home/goverlord/wire-pod && sudo ./update.sh && sudo ./setup.sh daemon-enable )
  sudo systemctl start wire-pod
}

alias gorepo='cd /home/goverlord/crushn8r_git/GOPOD'

