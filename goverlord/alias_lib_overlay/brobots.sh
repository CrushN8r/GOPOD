# brobots.sh - GOPOD's terminal aliases. Each one's card: docs/alias_play_studio/ in the GOPOD repo.

GOPOD_LOCAL_CONFIG_PATH="${GOPOD_LOCAL_CONFIG_PATH:-$HOME/.gopod_alias_lib/local_config.sh}"
[ -f "$GOPOD_LOCAL_CONFIG_PATH" ] && . "$GOPOD_LOCAL_CONFIG_PATH"
# where GOPOD is: GOPOD_ROOT in local_config.sh (gopod_paths.sh writes it), else here
export GOPOD_ROOT="${GOPOD_ROOT:-$HOME/crushn8r_git/GOPOD}"

_GOPOD_NOTE_RUNNER_PATH="$GOPOD_ROOT/goverlord/runtime/songs/tools/song_robots_001.py"

_BROBOTS_WHEEL_WAKE_RELEASE_SETTLE_SECONDS=2.5
_BROBOTS_WHEEL_WAKE_POST_REASSUME_SETTLE_SECONDS=0.5

GOPOD_EXPECTED_AUDIO_SINK=""
GOPOD_EXPECTED_AUDIO_SOURCE=""
_GOPOD_AUDIO_CONFIG_PATH="$(dirname "${BASH_SOURCE[0]}")/gopod_audio_config.sh"
if [ -f "$_GOPOD_AUDIO_CONFIG_PATH" ]; then
  source "$_GOPOD_AUDIO_CONFIG_PATH"
fi

_gopod_set_audio_routing() {
  command -v pactl >/dev/null 2>&1 || return 0
  if [ -z "$GOPOD_EXPECTED_AUDIO_SINK" ] || [ -z "$GOPOD_EXPECTED_AUDIO_SOURCE" ]; then
    echo "AUDIO_ROUTING_SET_SKIPPED no gopod_audio_config.sh (see gopod_audio_config.example.sh)" >&2
    return 0
  fi
  if pactl set-default-sink "$GOPOD_EXPECTED_AUDIO_SINK" 2>/dev/null \
    && pactl set-default-source "$GOPOD_EXPECTED_AUDIO_SOURCE" 2>/dev/null; then
    echo "AUDIO_ROUTING_SET speakers=Built-in Audio Analog Stereo mic=USB Audio Mono"
  else
    echo "AUDIO_ROUTING_SET_FAILED check 'pactl list short sinks' / 'pactl list short sources'" >&2
  fi
}

_live_robots_read_key() {
  local k rest
  IFS= read -rsn1 k
  if [ -z "$k" ]; then
    echo enter
    return
  fi
  if [ "$k" = $'\x1b' ]; then
    if IFS= read -rsn2 -t 0.05 rest; then
      case "$rest" in
        '[A') echo up ;;
        '[B') echo down ;;
        '[C') echo down ;;  # right treated as "down" (advance), matches Python side
        '[D') echo up ;;    # left treated as "up" (back), matches Python side
        *) echo esc ;;
      esac
    else
      echo esc
    fi
    return
  fi
  case "$k" in
    y|Y) echo y ;;
    n|N) echo n ;;
    *) echo other ;;
  esac
}

# live_robots_prompt - asks: live robots? (y / n / Esc)
live_robots_prompt() {
  local live_choice highlight old_stty key
  if [ ! -t 0 ]; then
    read -r -p "live robots? y/n [default y]: " live_choice
    live_choice="${live_choice:-y}"
    if [ "$live_choice" = "n" ] || [ "$live_choice" = "N" ]; then
      echo 0
    else
      echo 1
    fi
    return
  fi

  highlight=0  # 0 = y (default), 1 = n
  old_stty="$(stty -g 2>/dev/null)"
  trap 'stty "$old_stty" 2>/dev/null' RETURN INT
  stty -echo -icanon min 1 time 0 2>/dev/null

  _live_robots_redraw() {
    if [ "$highlight" = 0 ]; then
      printf '\r\033[2Klive robots? [y] n  (arrows to move, Enter to select, ESC = abort): ' >&2
    else
      printf '\r\033[2Klive robots?  y [n]  (arrows to move, Enter to select, ESC = abort): ' >&2
    fi
  }
  _live_robots_redraw

  while true; do
    key="$(_live_robots_read_key)"
    case "$key" in
      up|down)
        highlight=$((1 - highlight))
        _live_robots_redraw
        ;;
      enter)
        printf '\n' >&2
        if [ "$highlight" = 0 ]; then live_choice=y; else live_choice=n; fi
        break
        ;;
      y) printf '\n' >&2; live_choice=y; break ;;
      n) printf '\n' >&2; live_choice=n; break ;;
      esc)
        printf '\n' >&2
        printf 'live robots prompt: ESC - aborting, phcal/pha0b will not start\n' >&2
        live_choice=abort
        break
        ;;
      *) : ;;
    esac
  done

  stty "$old_stty" 2>/dev/null
  trap - RETURN INT
  unset -f _live_robots_redraw

  if [ "$live_choice" = "abort" ]; then
    echo 2
  elif [ "$live_choice" = "n" ]; then
    echo 0
  else
    echo 1
  fi
}

_pha0b_prompt_range_choice() {
  local prompt="$1" max="$2" block_prefix="$3"
  local input
  read -r -p "$prompt" input
  if ! [[ "$input" =~ ^[0-9]+$ ]] || [ "$input" -lt 1 ] || [ "$input" -gt "$max" ]; then
    echo "${block_prefix} invalid_choice choice=$input" >&2
    return 1
  fi
  echo "$input"
}

_pha0b_prompt_choice() {
  local prompt="$1" choices="$2" default="$3" block_prefix="$4"
  local input c
  read -r -p "$prompt" input
  input="${input:-$default}"
  for c in $choices; do
    if [ "$input" = "$c" ]; then
      echo "$input"
      return 0
    fi
  done
  echo "${block_prefix} invalid_choice choice=$input" >&2
  return 1
}

_pha0b_prompt_yn() {
  local prompt="$1" fill_empty="$2" mode="$3"
  local choice
  read -r -p "$prompt" choice
  choice="${choice:-$fill_empty}"
  if [ "$mode" = "n-means-no" ]; then
    if [ "$choice" = "n" ] || [ "$choice" = "N" ]; then
      echo 0
    else
      echo 1
    fi
  else
    if [ "$choice" = "y" ] || [ "$choice" = "Y" ]; then
      echo 1
    else
      echo 0
    fi
  fi
}

# pha0b - play a song or a range of it, live or dry: alone opens the menu
pha0b() {
  if [ $# -eq 0 ]; then
    pha0b_menu
    return $?
  fi

  local song="$1"
  local point_a="$2"
  local point_b="$3"
  local robot="${4:-1}"

  if [ -z "$song" ] || [ -z "$point_a" ] || [ -z "$point_b" ]; then
    echo "PHA0B_USAGE pha0b <song> <point_a_step_id> <point_b_step_id> [robot]"
    echo "  song: bingo | nap"
    return 1
  fi

  local tools_dir="$GOPOD_ROOT/goverlord/runtime/songs/tools"
  local songs_dir="$GOPOD_ROOT/goverlord/runtime/songs"
  local runner=""
  local env_prefix=""
  local song_dir_export=""

  case "$song" in
    bingo)
      runner="golden_song_runner_001.py"
      env_prefix="GOPOD_GOLDEN_PLAYHEAD"
      song_dir_export="$(_song_dir_by_id brobots_bingo)"
      ;;
    nap)
      runner="golden_song_runner_001.py"
      env_prefix="GOPOD_GOLDEN_PLAYHEAD"
      song_dir_export="$(_song_dir_by_id brobots_baby_robots_sleep)"
      ;;
    *)
      echo "PHA0B_REFUSED song=$song unknown - must be one of: bingo nap"
      return 1
      ;;
  esac

  local live_gate
  if [ "$song" = "bait" ] && [ "$PHA0B_BAIT_NAV_ACTIVE" = "1" ]; then
    live_gate="$PHA0B_BAIT_LIVE_GATE"
  else
    live_gate="$(live_robots_prompt)"
  fi
  if [ "$live_gate" = "2" ]; then
    echo "PHA0B_ABORTED (ESC at live-robots prompt) - exiting, pha0b did not start"
    return 1
  fi

  local rich_display_live
  if [ "$song" = "bait" ] && [ "$PHA0B_BAIT_NAV_ACTIVE" = "1" ]; then
    rich_display_live="$PHA0B_BAIT_RICH_DISPLAY"
  else
    rich_display_live="$(_pha0b_prompt_yn "rich display on console? y/n [default y]: " "" n-means-no)"
  fi
  local rich_display_override=""
  if [ "$rich_display_live" = "0" ]; then
    rich_display_override="0"
  fi

  local phcal_song_dir=""
  case "$song" in
    bingo) phcal_song_dir="$(_song_dir_by_id brobots_bingo)" ;;
  esac
  local phcal_apply_knobs=""
  if [ -n "$phcal_song_dir" ]; then
    phcal_apply_knobs="$phcal_song_dir/knobs.json"
  fi
  if [ -n "$phcal_apply_knobs" ]; then
    local apply_live
    if [ "$song" = "bait" ] && [ "$PHA0B_BAIT_NAV_ACTIVE" = "1" ]; then
      apply_live="$PHA0B_BAIT_PHCAL_APPLY"
    else
      echo "* default to 'y'"
      apply_live="$(_pha0b_prompt_yn "apply phcal tweaks to this selected range? y/n " y y-means-yes)"
    fi
    if [ "$apply_live" = "1" ]; then
      local qualifying_ids
      qualifying_ids="$(python3 -c "
import sys
sys.path.insert(0, '$tools_dir')
from knobs_envelope_001 import load_knobs_envelope
_, d = load_knobs_envelope('$phcal_song_dir')
steps = d.get('steps', [])
ids = [s['step_id'] for s in steps]
try:
    ia = ids.index('$point_a')
    ib = ids.index('$point_b')
except ValueError:
    raise SystemExit(0)
lo, hi = (ia, ib) if ia <= ib else (ib, ia)
for s in steps[lo:hi + 1]:
    if s.get('note') in ('arm_cue', 'nod', 'head_nod', 'animation', 'wheel_nudge', 'brobots_ready_together'):
        print(s['step_id'])
")"
      if [ -n "$qualifying_ids" ]; then
        local apply_log apply_out apply_total=0 apply_changed=0 apply_blocked=0
        mkdir -p "$phcal_song_dir/runs"
        apply_log="$phcal_song_dir/runs/phcal_apply_$(date +%Y-%m-%d_%H-%M-%S).log"
        while IFS= read -r sid; do
          [ -z "$sid" ] && continue
          apply_total=$((apply_total + 1))
          apply_out="$(python3 $HOME/.gopod_alias_lib/phcal_apply_001.py "$sid" --yes --knobs "$phcal_apply_knobs" 2>&1)"
          printf '%s\n' "$apply_out" >> "$apply_log"
          case "$apply_out" in
            *PHCAL_APPLY_BLOCKED*) apply_blocked=$((apply_blocked + 1)) ;;
            *"<-- CHANGES"*) apply_changed=$((apply_changed + 1)) ;;
          esac
        done <<< "$qualifying_ids"
        echo "PLAYHEAD Calibrations Applied: $apply_changed of $apply_total steps changed$([ "$apply_blocked" -gt 0 ] && echo ", $apply_blocked blocked") (details: $apply_log)"
      else
        echo "PHA0B_PHCAL_APPLY no arm_cue/nod/head_nod steps found in range $point_a..$point_b"
      fi
    fi
  fi

  local robot_pick_song_dir=""
  case "$song" in
    nap|bingo) robot_pick_song_dir="$song_dir_export" ;;
  esac
  if [ -n "$robot_pick_song_dir" ]; then
    local pick_live
    echo "* default to 'n'"
    pick_live="$(_pha0b_prompt_yn "reassign a step's speaker (brobot_1/brobot_2)? y/n " "" y-means-yes)"
    if [ "$pick_live" = "1" ]; then
      local pick_step_id pick_speaker
      read -r -p "step_id to reassign: " pick_step_id
      read -r -p "new speaker (brobot_1/brobot_2): " pick_speaker
      if [ "$pick_speaker" = "brobot_1" ] || [ "$pick_speaker" = "brobot_2" ]; then
        python3 $HOME/.gopod_alias_lib/robot_pick_001.py "$pick_step_id" "$pick_speaker" --yes --knobs "$robot_pick_song_dir/knobs.json"
      else
        echo "PHA0B_ROBOT_PICK_BLOCKED speaker must be brobot_1 or brobot_2"
      fi
    fi
  fi

  local robot_filter_choice="both"
  if [ "$runner" = "golden_song_runner_001.py" ]; then
    if [ "$song" = "bait" ] && [ "$PHA0B_BAIT_NAV_ACTIVE" = "1" ]; then
      case "$PHA0B_BAIT_ROBOT_FILTER" in
        1|2|both) robot_filter_choice="$PHA0B_BAIT_ROBOT_FILTER" ;;
        *) echo "PHA0B_ROBOT_FILTER_BLOCKED invalid_choice choice=$PHA0B_BAIT_ROBOT_FILTER"; return 1 ;;
      esac
    else
      local rf_input
      echo "** anything entered outside selection range = exit **"
      echo "* default to '0'"
      rf_input="$(_pha0b_prompt_choice "run which robots? 1 / 2 / 0 for both [default]: " "1 2 0" "0" "PHA0B_ROBOT_FILTER_BLOCKED")" || return 1
      case "$rf_input" in
        1) robot_filter_choice="1" ;;
        2) robot_filter_choice="2" ;;
        0) robot_filter_choice="both" ;;
      esac
    fi
  fi

  local touch_off_choice=""
  if [ "$runner" = "golden_song_runner_001.py" ] && [ "$live_gate" -eq 1 ] && [ -n "$song_dir_export" ] && \
     python3 -c "
import sys
sys.path.insert(0, '$tools_dir')
from knobs_envelope_001 import load_knobs_envelope
_, d = load_knobs_envelope('$song_dir_export')
sys.exit(0 if d.get('touch_interrupt_off') else 1)
" 2>/dev/null; then
    echo "* default to 'y'"
    if [ "$(_pha0b_prompt_yn "turn touch interrupt off for this run? y/n " y y-means-yes)" = "1" ]; then
      touch_off_choice="1"
    else
      touch_off_choice="0"
    fi
  fi

  local -a _golden_robot_passes
  if [ "$song" = "bait" ] && [ "$robot_filter_choice" = "both" ]; then
    _golden_robot_passes=("1" "2")
  else
    _golden_robot_passes=("")
  fi

  local status=0
  local _pass_num=0
  for _golden_robot_pass in "${_golden_robot_passes[@]}"; do
    _pass_num=$((_pass_num + 1))
    if [ "$_pass_num" -gt 1 ]; then
      echo "PHA0B_BAIT_MULTI_PASS_SETTLE sleeping 1.5s before brobot 2's pass"
      sleep 1.5
    fi

    local stderr_capture
    stderr_capture="$(mktemp)"
    (
      cd "$tools_dir" && \
      export "${env_prefix}_FROM=$point_a" && \
      export "${env_prefix}_TO=$point_b" && \
      export "${env_prefix}_WAKE=1" && \
      if [ -n "$song_dir_export" ]; then export GOPOD_CONTROL_SONG_DIR="$song_dir_export"; fi && \
      if [ -n "$song_dir_export" ] && [ "$runner" = "golden_song_runner_001.py" ]; then export GOPOD_GOLDEN_SONG_DIR="$song_dir_export"; fi && \
      if [ "$song" != "bingo" ]; then export GOPOD_CONTROL_SONG_ROBOT="$robot"; fi && \
      if [ -n "$_golden_robot_pass" ]; then
        export GOPOD_GOLDEN_ROBOT="$_golden_robot_pass"
      elif [ "$runner" = "golden_song_runner_001.py" ] && [ "$robot_filter_choice" != "both" ]; then
        export GOPOD_GOLDEN_ROBOT="$robot_filter_choice"
      fi && \
      if [ "$runner" = "golden_song_runner_001.py" ]; then export GOPOD_GOLDEN_ROBOT_FILTER="$robot_filter_choice"; fi && \
      if [ -n "$touch_off_choice" ]; then export GOPOD_GOLDEN_TOUCH_INTERRUPT_OFF="$touch_off_choice"; fi && \
      if [ "$_pass_num" -lt "${#_golden_robot_passes[@]}" ]; then export GOPOD_GOLDEN_SUPPRESS_PROMOTE=1; fi && \
      if [ "$live_gate" -eq 1 ]; then export GOPOD_ALLOW_LIVE_ROBOT_SPEECH=1; fi && \
      if [ -n "$rich_display_override" ]; then export GOPOD_CONSOLE_RICH_DISPLAY="$rich_display_override"; fi && \
      python3 "$runner"
    ) 2> >(tee "$stderr_capture" >&2) | tee "$HOME/.gopod_alias_lib/pha0b_run.log"
    status="${PIPESTATUS[0]}"

    local blocked_line=""
    if [ "$status" -ne 0 ]; then
      blocked_line="$(grep -o 'BLOCKED:.*' "$stderr_capture" | tail -1)"
    fi
    rm -f "$stderr_capture"
    if [ "$status" -ne 0 ]; then
      break
    fi
  done

  if [ "$status" -ne 0 ]; then
    if [ -n "$blocked_line" ]; then
      echo "PHA0B_BLOCKED $blocked_line"
    else
      echo "PHA0B_FAILED unexpected error (see trace above)"
    fi
    return 1
  fi
}

# _pha0b_menu_key - a folder number as typed or as on disk, its leading zeros dropped (07 and 7 alike), lower case
_pha0b_menu_key() {
  local k="${1,,}"
  k="${k#"${k%%[!0]*}"}"
  [ -z "$k" ] && [ -n "$1" ] && k="0"
  printf '%s' "$k"
}

# pha0b_menu - the song menu pha0b opens
pha0b_menu() {
  local songs_dir="$GOPOD_ROOT/goverlord/runtime/songs"

  while true; do
  local -A dir_by_key=()
  echo "PHA0B_MENU songs on disk, each by its folder number:"
  for d in "$songs_dir"/*/; do
    local name key
    name="$(basename "$d")"
    [ "$name" = "zzz_archives" ] && continue
    [ "$name" = "tools" ] && continue
    key="${name%%_*}"
    [ -z "$key" ] && key="new"
    dir_by_key[$(_pha0b_menu_key "$key")]="$name"
    echo "  $key. ${name#"${name%%_*}"_}"
  done
  if [ "${#dir_by_key[@]}" -eq 0 ]; then
    echo "PHA0B_MENU_BLOCKED no_songs_found dir=$songs_dir"
    return 1
  fi
  echo "  p. PLAYHEAD Calibrations (PHCAL.md)"
  echo "  n. Song Notation / Score"

  echo "Please note:"
  echo "  see songs/tools/README.md for the song-tools - run via their own aliases, not from here"

  echo "** anything entered outside selection range will exit **"
  local dir_choice
  read -r -p "Pick a song by its folder number (7 or 07; p, n; Enter to exit): " dir_choice
  dir_choice="$(_pha0b_menu_key "$dir_choice")"

  if [ "$dir_choice" = "p" ]; then
    ( cd "$(dirname "${BASH_SOURCE[0]}")" && python3 phcal_isolate_001.py )
    continue
  fi

  if [ "$dir_choice" = "n" ]; then
    _pha0b_notation_flow
    continue
  fi

  if [ -z "$dir_choice" ] || [ -z "${dir_by_key[$dir_choice]}" ]; then
    echo "PHA0B_MENU_BLOCKED no song numbered '$dir_choice' - exit"
    return 1
  fi
  local chosen_dir="${dir_by_key[$dir_choice]}"

  local song=""
  case "$(_song_id_of_dir "$songs_dir/$chosen_dir")" in
    brobots_bingo) song="bingo" ;;
    brobots_baby_robots_sleep) song="nap" ;;
  esac
  case "$chosen_dir" in
    01b_brobots_bingo_game)
      local bingo_game_run_choice
      echo "** default to '1' **"
      read -r -p "bingo game run 1 (continuous) or run 2 (pause for backpack rub) [1/2]: " bingo_game_run_choice
      local bingo_game_grid_choice
      echo "** default to '75' **"
      read -r -p "bingo game grid size, 75 or 90 [default 75]: " bingo_game_grid_choice
      bingo_game_grid_choice="${bingo_game_grid_choice:-75}"
      if [ "$bingo_game_grid_choice" != "75" ] && [ "$bingo_game_grid_choice" != "90" ]; then
        echo "PHA0B_BINGO_GAME_BAD_GRID value=$bingo_game_grid_choice - defaulting to 75"
        bingo_game_grid_choice="75"
      fi
      if [ "$bingo_game_run_choice" = "2" ]; then
        gobingo --pause-for-touch --grid-size "$bingo_game_grid_choice"
      else
        gobingo --grid-size "$bingo_game_grid_choice"
      fi
      return $?
      ;;
    *)
      if [ -z "$song" ]; then
        echo "PHA0B_MENU_REFUSED song_dir=$chosen_dir no playhead wired for this song yet under pha0b's own song keyword list (bingo|nap) - see pha0b()'s case statement above"
        return 1
      fi
      ;;
  esac

  if [ "$song" = "bait" ]; then
    local bait_nav_out bait_nav_status
    bait_nav_out="$( cd "$(dirname "${BASH_SOURCE[0]}")" && python3 phcal_isolate_001.py --pha0b-bait-nav )"
    bait_nav_status=$?
    echo "$bait_nav_out"
    local bait_result_line
    bait_result_line="$(echo "$bait_nav_out" | grep '^PHA0B_BAIT_NAV_RESULT ')"
    if [ "$bait_nav_status" -ne 0 ] || [ -z "$bait_result_line" ]; then
      echo "PHA0B_MENU_BLOCKED bait nav did not complete"
      return 1
    fi
    local point_a point_b
    point_a="$(echo "$bait_result_line" | sed -n 's/.*point_a=\([^ ]*\).*/\1/p')"
    point_b="$(echo "$bait_result_line" | sed -n 's/.*point_b=\([^ ]*\).*/\1/p')"
    local bait_gap_seconds
    bait_gap_seconds="$(echo "$bait_result_line" | sed -n 's/.*reporter_gap_seconds=\([^ ]*\).*/\1/p')"
    echo "PHA0B_MENU_REPORTER_GAP override=$bait_gap_seconds - reporter gaps in $point_a..$point_b will pause ${bait_gap_seconds}s (this shell session only, until unset)"
    export GOPOD_BINGO_REPORTER_GAP_OVERRIDE="$bait_gap_seconds"
    export GOPOD_GOLDEN_REPORTER_GAP_OVERRIDE="$bait_gap_seconds"
    export PHA0B_BAIT_NAV_ACTIVE=1
    export PHA0B_BAIT_LIVE_GATE
    PHA0B_BAIT_LIVE_GATE="$(echo "$bait_result_line" | sed -n 's/.*live_gate=\([^ ]*\).*/\1/p')"
    export PHA0B_BAIT_PHCAL_APPLY
    PHA0B_BAIT_PHCAL_APPLY="$(echo "$bait_result_line" | sed -n 's/.*phcal_apply_choice=\([^ ]*\).*/\1/p')"
    export PHA0B_BAIT_ROBOT_FILTER
    PHA0B_BAIT_ROBOT_FILTER="$(echo "$bait_result_line" | sed -n 's/.*robot_filter=\([^ ]*\).*/\1/p')"
    export PHA0B_BAIT_RICH_DISPLAY
    PHA0B_BAIT_RICH_DISPLAY="$(echo "$bait_result_line" | sed -n 's/.*rich_display=\([^ ]*\).*/\1/p')"
    pha0b "$song" "$point_a" "$point_b"
    local pha0b_status=$?
    unset PHA0B_BAIT_NAV_ACTIVE PHA0B_BAIT_LIVE_GATE PHA0B_BAIT_PHCAL_APPLY PHA0B_BAIT_ROBOT_FILTER PHA0B_BAIT_RICH_DISPLAY
    return $pha0b_status
  fi

  local tools_dir="$GOPOD_ROOT/goverlord/runtime/songs/tools"
  local song_dir="$songs_dir/$chosen_dir"
  local knobs_path
  knobs_path="$(python3 -c "
import sys
sys.path.insert(0, '$tools_dir')
from knobs_envelope_001 import resolve_active_knobs_path
print(resolve_active_knobs_path('$song_dir'))
")"
  if [ ! -s "$knobs_path" ]; then
    echo "PHA0B_MENU_BLOCKED knobs_missing path=$knobs_path"
    return 1
  fi

  local rows
  rows="$(python3 -c "
import sys
sys.path.insert(0, '$tools_dir')
from knobs_envelope_001 import load_knobs_envelope
_, d = load_knobs_envelope('$song_dir')
steps = d.get('steps', [])
has_sections = any(s.get('section') for s in steps)
if has_sections:
    print('MODE=SECTIONS')
    order = []
    groups = {}
    for s in steps:
        sec = s.get('section')
        if sec not in groups:
            groups[sec] = []
            order.append(sec)
        groups[sec].append(s['step_id'])
    for sec in order:
        ids = groups[sec]
        print(sec + '|' + ids[0] + '|' + ids[-1])
else:
    print('MODE=STEPS')
    for s in steps:
        sid = s['step_id']
        print(sid + '|' + sid + '|' + sid)
")"

  local mode
  mode="$(echo "$rows" | head -1)"
  local data
  data="$(echo "$rows" | tail -n +2)"
  if [ -z "$data" ]; then
    echo "PHA0B_MENU_BLOCKED no_steps_found dir=$chosen_dir"
    return 1
  fi

  if [ "$mode" = "MODE=STEPS" ]; then
    echo "PHA0B_MENU $chosen_dir: no divisions - step-id mode only"
  else
    echo "PHA0B_MENU $chosen_dir divisions:"
  fi
  echo "  0. Keyboard 0 (zero) for full song"

  local -a label_array first_array last_array
  i=1
  while IFS='|' read -r label first last; do
    label_array[$i]="$label"
    first_array[$i]="$first"
    last_array[$i]="$last"
    if [ "$first" = "$last" ]; then
      echo "  $i. $label"
    else
      echo "  $i. $label  (first=$first last=$last)"
    fi
    i=$((i + 1))
  done <<< "$data"
  local div_count=$((i - 1))

  local full_song=0
  local skip_point_b=0
  local a_choice
  read -r -p "Pick Point A [1-$div_count]: " a_choice
  if [ "$a_choice" = "0" ]; then
    full_song=1
    skip_point_b=1
    a_choice=1
  elif [ -z "$a_choice" ]; then
    full_song=1
    a_choice=1
  elif [[ "$a_choice" =~ ^[0-9]+$ ]] && [ "$a_choice" -gt "$div_count" ]; then
    full_song=1
    a_choice=1
  elif ! [[ "$a_choice" =~ ^[0-9]+$ ]]; then
    echo "PHA0B_MENU_BLOCKED invalid_choice choice=$a_choice"
    return 1
  else
    local a_typed="$a_choice"
    if [ "$a_choice" -lt 1 ]; then
      a_choice=1
    elif [ "$a_choice" -gt "$div_count" ]; then
      a_choice="$div_count"
    fi
    if [ "$a_choice" != "$a_typed" ]; then
      echo "PHA0B_CLAMP point_a: typed=$a_typed -> $a_choice"
    fi
  fi

  local b_choice
  if [ "$skip_point_b" -eq 1 ]; then
    b_choice="$div_count"
  else
    read -r -p "Pick Point B [$a_choice-$div_count]: " b_choice
    if [ -z "$b_choice" ]; then
      full_song=1
    elif [[ "$b_choice" =~ ^[0-9]+$ ]] && { [ "$b_choice" -eq 0 ] || [ "$b_choice" -gt "$div_count" ]; }; then
      full_song=1
    elif ! [[ "$b_choice" =~ ^[0-9]+$ ]]; then
      echo "PHA0B_MENU_BLOCKED invalid_choice choice=$b_choice"
      return 1
    else
      local b_typed="$b_choice"
      if [ "$b_choice" -lt "$a_choice" ]; then
        b_choice="$a_choice"
      elif [ "$b_choice" -gt "$div_count" ]; then
        b_choice="$div_count"
      fi
      if [ "$b_choice" != "$b_typed" ]; then
        echo "PHA0B_CLAMP point_b: typed=$b_typed -> $b_choice"
      fi
    fi
  fi

  local point_a point_b
  if [ "$full_song" -eq 1 ]; then
    point_a="${first_array[1]}"
    point_b="${last_array[$div_count]}"
  else
    point_a="${first_array[$a_choice]}"
    point_b="${last_array[$b_choice]}"
  fi

  if [ "$song" = "bingo" ] || [ "$song" = "bait" ] || [ "$song" = "control" ]; then
    local gap_live
    echo "* default to 'y'"
    gap_live="$(_pha0b_prompt_yn "apply reporter gaps to this selected range? y/n " "" n-means-no)"
    if [ "$gap_live" = "0" ]; then
      export GOPOD_BINGO_REPORTER_GAP_OVERRIDE=0
      export GOPOD_GOLDEN_REPORTER_GAP_OVERRIDE=0
      echo "PHA0B_MENU_REPORTER_GAP override=0 - reporter gaps in $point_a..$point_b will pause 0s (this shell session only, until unset)"
    else
      local gap_seconds
      read -r -p "reporter gaps in seconds? [default = 0] " gap_seconds
      if [ -z "$gap_seconds" ]; then
        gap_seconds=0
      elif ! printf '%s' "$gap_seconds" | grep -Eq '^[0-9]+(\.[0-9]+)?$'; then
        echo "PHA0B_MENU_REPORTER_GAP invalid input '$gap_seconds' - please enter a number"
        read -r -p "reporter gaps in seconds? [default = 0] " gap_seconds
        if [ -z "$gap_seconds" ]; then
          gap_seconds=0
        elif ! printf '%s' "$gap_seconds" | grep -Eq '^[0-9]+(\.[0-9]+)?$'; then
          echo "PHA0B_MENU_REPORTER_GAP still invalid ('$gap_seconds') - falling back to 0"
          gap_seconds=0
        fi
      fi
      export GOPOD_BINGO_REPORTER_GAP_OVERRIDE="$gap_seconds"
      export GOPOD_GOLDEN_REPORTER_GAP_OVERRIDE="$gap_seconds"
      echo "PHA0B_MENU_REPORTER_GAP override=$gap_seconds - reporter gaps in $point_a..$point_b will pause ${gap_seconds}s (this shell session only, until unset)"
    fi
  fi

  pha0b "$song" "$point_a" "$point_b"
  return $?
  done
}

_song_dir_by_id() {
  python3 $GOPOD_ROOT/goverlord/runtime/songs/tools/song_folders_001.py "$1"
}
_song_id_of_dir() {
  python3 -c 'import json,sys; print(json.load(open(sys.argv[1]+"/knobs.json")).get("song_id",""))' "$1" 2>/dev/null
}

_score_song_dir() {
  local song="$1"
  local songs_dir="$GOPOD_ROOT/goverlord/runtime/songs"
  case "$song" in
    bingo)   _song_dir_by_id brobots_bingo ;;
    nap)     _song_dir_by_id brobots_baby_robots_sleep ;;
    *)
      echo "SCORE_REFUSED song=$song unknown - must be one of: bingo nap" >&2
      return 1
      ;;
  esac
}

# score - a song's score on the screen: [song] [narrative]
score() {
  local song="${1:-bingo}"
  local mode="${2:-field-dump}"
  local song_dir
  song_dir="$(_score_song_dir "$song")" || return 1
  local narrative_flag=""
  [ "$mode" = "narrative" ] && narrative_flag="--narrative"
  ( cd "$GOPOD_ROOT/goverlord/runtime/songs/tools" && \
    python3 print_song_score_001.py "$song_dir" $narrative_flag )
}

# score-save - the score page saved in the song's notation/ folder: [song] [narrative]
score-save() {
  local song="${1:-bingo}"
  local mode="${2:-field-dump}"
  local song_dir
  song_dir="$(_score_song_dir "$song")" || return 1
  local notation_dir="$song_dir/notation"
  mkdir -p "$notation_dir"
  local ts
  ts="$(date +%Y%m%d_%H%M%S)"
  local narrative_flag="" name_part="score"
  if [ "$mode" = "narrative" ]; then
    narrative_flag="--narrative"
    name_part="narrative"
  fi
  local out_file="$notation_dir/${song}_${name_part}_${ts}.txt"
  ( cd "$GOPOD_ROOT/goverlord/runtime/songs/tools" && \
    python3 print_song_score_001.py "$song_dir" $narrative_flag ) > "$out_file"
  echo "SCORE_SAVED $out_file"
}

_pha0b_notation_flow() {
  local notation_songs="bingo nap"
  local -a notation_song_array
  local i=1
  echo "PHA0B_NOTATION songs:"
  local kw
  for kw in $notation_songs; do
    notation_song_array[$i]="$kw"
    echo "  $i. $kw"
    i=$((i + 1))
  done
  local notation_song_count=$((i - 1))
  echo "** anything entered outside selection range = exit **"
  local song_choice
  song_choice="$(_pha0b_prompt_range_choice "Pick a song [1-$notation_song_count, 0 to exit]: " "$notation_song_count" "PHA0B_NOTATION_BLOCKED")" || return 1
  local notation_song="${notation_song_array[$song_choice]}"

  _score_song_dir "$notation_song" > /dev/null || return 0

  echo "* default to 'field-dump'"
  local mode_choice
  mode_choice="$(_pha0b_prompt_choice "mode: field-dump / narrative [default field-dump]: " "field-dump narrative" "field-dump" "PHA0B_NOTATION_BLOCKED")" || return 1

  echo "* default to 'screen'"
  local dest_choice
  dest_choice="$(_pha0b_prompt_choice "screen or save: screen / save [default screen]: " "screen save" "screen" "PHA0B_NOTATION_BLOCKED")" || return 1

  if [ "$dest_choice" = "save" ]; then
    score-save "$notation_song" "$mode_choice"
  else
    score "$notation_song" "$mode_choice"
  fi
}

# phcal - tune one move on one robot
phcal() {
  local primitive="$1"

  if [ -z "$primitive" ]; then
    ( cd "$(dirname "${BASH_SOURCE[0]}")" && python3 phcal_isolate_001.py )
    return $?
  fi

  local -a live_env=()
  local live_gate
  live_gate="$(live_robots_prompt)"
  if [ "$live_gate" = "2" ]; then
    echo "PHCAL_ABORTED (ESC at live-robots prompt) - exiting, phcal did not start"
    return 1
  fi
  if [ "$live_gate" = "1" ]; then
    live_env=(GOPOD_ALLOW_LIVE_ROBOT_SPEECH=1)
  fi

  local robot="$2"
  if [ -z "$robot" ]; then
    echo "PHCAL_USAGE phcal <arm|nod|rattle> <robot 1|2> [reps] [--hold S] [--speed N] [--cycles N] [--volume N]"
    echo "  arm:     phcal arm <robot> [--hold S] [--speed N] [--cycles N]  - one or more arm cues (rest->up->rest), reps=cycles, hold=hold between reps"
    echo "  nod:     phcal nod <robot> [reps] [--hold S] [--speed N]       - one or more nods (default 1 rep), hold=hold between reps"
    echo "  rattle:  phcal rattle <robot> [--volume N]                     - one rattle, volume 1-5 (default 5)"
    echo "  (--cycles is arm-only; nod repeats via the positional [reps] instead)"
    echo "  (bare 'phcal' with no arguments launches the guided prompt flow instead)"
    return 1
  fi

  shift 2
  ( cd "$(dirname "${BASH_SOURCE[0]}")" && \
    if [ "${#live_env[@]}" -gt 0 ]; then export "${live_env[@]}"; fi && \
    python3 phcal_isolate_001.py "$primitive" "$robot" "$@" )
}

# tempo-set - a song's tempo, walked through
tempo-set() {
  local songs_dir="$GOPOD_ROOT/goverlord/runtime/songs"
  local -a dir_array
  local i=1
  echo "TEMPO_SET songs on disk:"
  for d in "$songs_dir"/*/; do
    local name
    name="$(basename "$d")"
    [ "$name" = "zzz_archives" ] && continue
    dir_array[$i]="$name"
    echo "  $i. $name"
    i=$((i + 1))
  done
  local dir_count=$((i - 1))
  local dir_choice
  read -r -p "Pick a song [1-$dir_count]: " dir_choice
  if ! [[ "$dir_choice" =~ ^[0-9]+$ ]] || [ "$dir_choice" -lt 1 ] || [ "$dir_choice" -gt "$dir_count" ]; then
    echo "TEMPO_SET_BLOCKED invalid_choice choice=$dir_choice"
    return 1
  fi
  local chosen_dir="${dir_array[$dir_choice]}"
  local knobs_path="$songs_dir/$chosen_dir/knobs.json"
  if [ ! -f "$knobs_path" ]; then
    echo "TEMPO_SET_BLOCKED no knobs.json found for $chosen_dir at $knobs_path"
    return 1
  fi

  echo "Mode:"
  echo "  A. set the song's GLOBAL tempo (whole-song ease)"
  echo "  B. set ONE step's tempo_factor (+ optional comment)"
  local mode_choice
  read -r -p "pick a mode [A/B]: " mode_choice

  ( cd "$(dirname "${BASH_SOURCE[0]}")" && \
    if [ "$mode_choice" = "A" ] || [ "$mode_choice" = "a" ]; then
      local value
      read -r -p "new global_tempo (0.0-9.9): " value
      python3 tempo_set_001.py set-global "$value" --knobs "$knobs_path"
      read -r -p "apply the above? y/n: " apply_choice
      if [ "$apply_choice" = "y" ] || [ "$apply_choice" = "Y" ]; then
        python3 tempo_set_001.py set-global "$value" --yes --knobs "$knobs_path"
      fi
    elif [ "$mode_choice" = "B" ] || [ "$mode_choice" = "b" ]; then
      local step_ids
      step_ids="$(python3 -c "
import sys
sys.path.insert(0, __import__('os').environ['GOPOD_ROOT'] + '/goverlord/runtime/songs/tools')
from knobs_envelope_001 import load_knobs_envelope
_, envelope = load_knobs_envelope('$songs_dir/$chosen_dir')
for s in envelope.get('steps', []):
    print(s.get('step_id'))
")"
      if [ -z "$step_ids" ]; then
        echo "TEMPO_SET_BLOCKED no steps found for $chosen_dir"
        return 1
      fi
      local -a step_array
      local si=1
      echo "steps:"
      while IFS= read -r sid; do
        [ -z "$sid" ] && continue
        step_array[$si]="$sid"
        echo "  $si. $sid"
        si=$((si + 1))
      done <<< "$step_ids"
      local step_count=$((si - 1))
      local step_choice
      read -r -p "pick a step [1-$step_count]: " step_choice
      if ! [[ "$step_choice" =~ ^[0-9]+$ ]] || [ "$step_choice" -lt 1 ] || [ "$step_choice" -gt "$step_count" ]; then
        echo "TEMPO_SET_BLOCKED invalid_choice choice=$step_choice"
        return 1
      fi
      local step_id="${step_array[$step_choice]}"
      local factor comment
      read -r -p "new tempo_factor (default 1.0): " factor
      factor="${factor:-1.0}"
      read -r -p "tempo_comment (optional, Enter to leave unchanged): " comment
      local -a comment_flag=()
      if [ -n "$comment" ]; then comment_flag=(--comment "$comment"); fi
      python3 tempo_set_001.py set-buffer "$step_id" --factor "$factor" "${comment_flag[@]}" --knobs "$knobs_path"
      read -r -p "apply the above? y/n: " apply_choice
      if [ "$apply_choice" = "y" ] || [ "$apply_choice" = "Y" ]; then
        python3 tempo_set_001.py set-buffer "$step_id" --factor "$factor" "${comment_flag[@]}" --yes --knobs "$knobs_path"
      fi
    else
      echo "TEMPO_SET_BLOCKED mode must be A or B"
      return 1
    fi
  )
}

_ROBOT_SLEEP_DIRECT_BIN="$GOPOD_ROOT/goverlord/wire_pod_overlay/chipper/gopod_probes/tools/direct_sdk_robot_sleep_001"

_ROBOT_INFO_DIRECT_BIN="$GOPOD_ROOT/goverlord/wire_pod_overlay/chipper/gopod_probes/tools/direct_sdk_robot_info_001"

_CUBE_BLIP_DIRECT_BIN="$GOPOD_ROOT/goverlord/wire_pod_overlay/chipper/gopod_probes/tools/direct_sdk_cube_blip_001"
_CUBE_BLIP_DIRECT_SRC="$GOPOD_ROOT/goverlord/wire_pod_overlay/chipper/gopod_probes/tools/direct_sdk_cube_blip_001.go"

_GOPOD_SLEEP_FIRST_WAKE_SETTLE_SECONDS="${GOPOD_SLEEP_FIRST_WAKE_SETTLE_SECONDS:-3}"

_gopod_robot_serial() {
    python3 - "$1" <<'PYEOF'
import json, os, sys
label = sys.argv[1].upper()
key = {"ESN01": "brobot_1", "ESN02": "brobot_2"}.get(label)
out = sys.argv[1]
if key:
    for path, k in ((os.environ["GOPOD_ROOT"] + "/goverlord/wire_pod_overlay/chipper/gopod_brobots_now.json", key), (os.path.expanduser("~/.gopod_esns.json"), label)):
        try:
            v = json.load(open(path)).get(k)
            if v and v != "no-brobot-2":
                out = v
                break
        except (OSError, ValueError):
            pass
print(out)
PYEOF
}

# gobingo - the live Chocolate Bingo game, Brobot 2's angry reactor alongside
gobingo() {
    (
        cd $HOME/wire-pod || exit 1

        $GOPOD_ROOT/goverlord/runtime/songs/01b_brobots_bingo_game/bingo_reactor/.venv/bin/python3 \
            $GOPOD_ROOT/goverlord/runtime/songs/01b_brobots_bingo_game/bingo_reactor/bingo_reactor_001.py &
        local reactor_pid=$!
        trap 'kill "$reactor_pid" 2>/dev/null' EXIT INT TERM

        WIREPOD_EX_TMP_PATH=$HOME/crushn8r_git/SDK/sources/vectorx/vectorfs/tmp \
        WIREPOD_EX_DATA_PATH=$HOME/crushn8r_git/SDK/sources/vectorx/vectorfs/data \
        WIREPOD_EX_NVM_PATH=$HOME/crushn8r_git/SDK/sources/vectorx/vectorfs/nvm \
        $GOPOD_ROOT/goverlord/runtime/songs/01b_brobots_bingo_game/bin/vectorx-gobingo \
            --serial "$(_gopod_robot_serial ESN01)" \
            --locale en-US \
            --speechText bingo \
            --chat-file $GOPOD_ROOT/goverlord/runtime/room_mic/live_chat_messages.json \
            "$@"
    )
}

# gohockey - VR/AR air hockey: [2] Brobot 2 plays
gohockey() {
  local who="Brobot 1"
  [ "$1" = "2" ] && who="Brobot 2"
  ~/miniforge3/envs/gopod-coral39/bin/python $GOPOD_ROOT/goverlord/wire_pod_overlay/chipper/gopod_probes/tools/gopod_vr_air_hockey.py --player "$who"
}

_gopod_robot_ip() {
    local serial; serial="$(_gopod_robot_serial "ESN0$1")"
    python3 - "$serial" <<'PYEOF'
import json, os, sys
try:
    for r in json.load(open(os.path.expanduser("~") + "/wire-pod/chipper/jdocs/botSdkInfo.json")).get("robots", []):
        if r.get("esn") == sys.argv[1]:
            print(r.get("ip_address", ""))
except (OSError, ValueError):
    pass
PYEOF
}
_gopod_robot_ssh() {
    ssh -q -o BatchMode=yes -o ConnectTimeout=8 -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null \
        -o PubkeyAcceptedAlgorithms=+ssh-rsa -o HostKeyAlgorithms=+ssh-rsa \
        -i "$HOME/.ssh/vector_unlock/ssh_root_key" "root@$1" "$2"
}

# _gopod_robot_os - which OS a Brobot runs, by /etc/os-version: rebuild (1.x, the 1.6 rebuild), wireos (later), or "" (not reached)
_gopod_robot_os() {
    case "$(_gopod_robot_ssh "$1" 'cat /etc/os-version' 2>/dev/null)" in
        1.*) echo rebuild ;; "") echo "" ;; *) echo wireos ;;
    esac
}

# gofps - the face's frame rate: 30|60 [1|2] (after a reboot)
gofps() {
    local want="$1" which="${2:-1 2}" n ip
    for n in $which; do
        ip="$(_gopod_robot_ip "$n")"
        if [ -z "$ip" ]; then echo "Brobot $n: not in Wire-Pod's robot list"; continue; fi
        case "$(_gopod_robot_os "$ip")" in
            wireos) echo "Brobot $n: WireOS - frame rate is a 1.6 rebuild setting, skipped"; continue ;;
            "") echo "Brobot $n: not reached"; continue ;;
        esac
        case "$want" in
            30) _gopod_robot_ssh "$ip" 'touch /data/data/rebuild/using-30-fps' && echo "Brobot $n: set to 30 fps - reboot Brobot $n now for it to take effect" ;;
            60) _gopod_robot_ssh "$ip" 'rm -f /data/data/rebuild/using-30-fps' && echo "Brobot $n: set to 60 fps - reboot Brobot $n now for it to take effect" ;;
            "") if _gopod_robot_ssh "$ip" 'test -e /data/data/rebuild/using-30-fps'; then echo "Brobot $n: set to 30 fps"; else echo "Brobot $n: set to 60 fps"; fi ;;
            *) echo "usage: gofps 30|60 [1|2]"; return 1 ;;
        esac
    done
}

# mouth1, mouth2, mouths - a Brobot's mouth, under its own eyes while it speaks (its WireOS build): on | off, or the
# words for it to say; nothing typed: a test line. Off lasts until the Brobot restarts. mouths: Brobot 1, then Brobot 2.
mouth1() { _brobot_mouth 1 "$@"; }

# leds1, leds2 - a Brobot's backpack lights at rest show his eye colour (his WireOS build): a colour -
# red, orange, yellow, green, teal, blue, purple, pink, white - for 10 s, or "cycle" for each in turn,
# 3 s apart. First his saved eye colour is snapshot (~/.gopod_alias_lib/leds_snapshot_N.json); after the
# test it is put back from that file, and the file goes. A snapshot left behind (a test cut short) is put
# back first. Vector's own lights (charging, listening, low battery) show over it - look with him off
# the charger.
_brobot_leds_snapshot() {  # _brobot_leds_snapshot <esn> <file>: his saved eye colour from Wire-Pod
    python3 - "$1" "$2" <<'PYEOF'
import json, os, sys
d = json.load(open(os.path.expanduser("~/wire-pod/chipper/jdocs/jdocs.json")))
for r in (d if isinstance(d, list) else d.values()):
    if r.get("thing") == "vic:" + sys.argv[1] and "RobotSettings" in r.get("name", ""):
        c = json.loads(r["jdoc"]["json_doc"]).get("custom_eye_color") or {}
        if "hue" in c and "saturation" in c:
            json.dump({"hue": c["hue"], "sat": c["saturation"]}, open(sys.argv[2], "w")); sys.exit(0)
sys.exit(1)
PYEOF
}
_brobot_leds_set() {  # _brobot_leds_set <esn> <hue> <sat>
    curl -s -m 10 "$GOPOD_WIREPOD_BASE_URL/api-sdk/custom_eye_color?serial=$1&hue=$2&sat=$3" >/dev/null
}
_brobot_leds_restore() {  # _brobot_leds_restore <n> <esn> <file>
    local h s
    h="$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["hue"])' "$3")" &&
    s="$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["sat"])' "$3")" &&
    _brobot_leds_set "$2" "$h" "$s" && rm -f "$3" && echo "Brobot $1 lights: his own colour back" ||
    { echo "Brobot $1 lights: his colour NOT put back - the snapshot stays in $3"; return 1; }
}
_brobot_leds() {
    local n="$1" c="${2:-}" esn snap h s list
    esn="$(_gopod_robot_serial "ESN0$n")"; snap="$HOME/.gopod_alias_lib/leds_snapshot_$n.json"
    case "$c" in
        cycle) list="red orange yellow green teal blue purple pink white" ;;
        red|orange|yellow|green|teal|blue|purple|pink|white) list="$c" ;;
        *) echo "Brobot $n lights: red, orange, yellow, green, teal, blue, purple, pink, white, or cycle"; return 1 ;;
    esac
    if [ -f "$snap" ]; then
        _brobot_leds_restore "$n" "$esn" "$snap" || return 1
    fi
    _brobot_leds_snapshot "$esn" "$snap" || { echo "Brobot $n lights: no saved colour found - nothing changed"; return 1; }
    for c in $list; do
        case "$c" in
            red) h=0 s=1 ;; orange) h=0.08 s=1 ;; yellow) h=0.16 s=1 ;; green) h=0.33 s=1 ;; teal) h=0.5 s=1 ;;
            blue) h=0.6 s=1 ;; purple) h=0.78 s=1 ;; pink) h=0.9 s=1 ;; white) h=0 s=0 ;;
        esac
        _brobot_leds_set "$esn" "$h" "$s" && echo "Brobot $n lights: $c" || echo "Brobot $n lights: $c - no answer from Wire-Pod"
        if [ "$list" = "$c" ]; then sleep 10; else sleep 3; fi
    done
    _brobot_leds_restore "$n" "$esn" "$snap"
}
leds1() { _brobot_leds 1 "$@"; }
leds2() { _brobot_leds 2 "$@"; }

# backpack1, backpack2 - a Brobot's backpack lights only, his eyes stay as they are (his WireOS build):
# a colour - red, orange, yellow, green, teal, blue, purple, pink, white - for 10 s, or "cycle" for
# each in turn, 3 s apart; then the backpack goes back to his eye colour. "off" keeps it dark until
# "on" gives it back to his eye colour. Vector's own lights (charging, listening, low battery) show
# over it.
_brobot_backpack_call() {  # _brobot_backpack_call <esn> <colours | clear>: his anim web page
    local ip
    ip="$(python3 -c '
import json, os, sys
for r in json.load(open(os.path.expanduser("~/wire-pod/chipper/jdocs/botSdkInfo.json")))["robots"]:
    if r["esn"] == sys.argv[1]: print(r["ip_address"].split(":")[0])' "$1")"
    [ -n "$ip" ] && curl -s -m 8 "http://$ip:8889/consolefunccall?func=GopodBackpack&args=$2" | grep -q GOPOD_BACKPACK
}
_brobot_backpack() {
    local n="$1" c="${2:-}" esn x list
    esn="$(_gopod_robot_serial "ESN0$n")"
    case "$c" in
        off) _brobot_backpack_call "$esn" "000000,000000,000000" && echo "Brobot $n backpack: off - on gives it back" ||
             { echo "Brobot $n backpack: no answer - is his WireOS build on him?"; return 1; }; return 0 ;;
        on) _brobot_backpack_call "$esn" clear && echo "Brobot $n backpack: his eye colour back" ||
             { echo "Brobot $n backpack: no answer - is his WireOS build on him?"; return 1; }; return 0 ;;
        cycle) list="red orange yellow green teal blue purple pink white" ;;
        red|orange|yellow|green|teal|blue|purple|pink|white) list="$c" ;;
        *) echo "Brobot $n backpack: red, orange, yellow, green, teal, blue, purple, pink, white, cycle, off, on"; return 1 ;;
    esac
    for c in $list; do
        case "$c" in
            red) x=ff0000 ;; orange) x=ff8000 ;; yellow) x=ffff00 ;; green) x=00ff00 ;; teal) x=00ffff ;;
            blue) x=0040ff ;; purple) x=8000ff ;; pink) x=ff00a0 ;; white) x=ffffff ;;
        esac
        if _brobot_backpack_call "$esn" "$x,$x,$x"; then echo "Brobot $n backpack: $c"
        else echo "Brobot $n backpack: no answer - is his WireOS build on him?"; return 1; fi
        if [ "$list" = "$c" ]; then sleep 10; else sleep 3; fi
    done
    _brobot_backpack_call "$esn" clear && echo "Brobot $n backpack: his eye colour back"
}
backpack1() { _brobot_backpack 1 "$@"; }
backpack2() { _brobot_backpack 2 "$@"; }
mouth2() { _brobot_mouth 2 "$@"; }
mouths() { mouth1 "$@"; mouth2 "$@"; }
_brobot_mouth() {  # <1|2> [on|off|words]
    local n="$1" ip serial web val; shift
    ip="$(_gopod_robot_ip "$n")"; ip="${ip%%:*}"; web="http://$ip:8889"
    [ -n "$ip" ] || { echo "Brobot $n: no address yet - start Wire-Pod first"; return 1; }
    val="$(curl -s -m 6 "$web/consolevarget?key=ProcFace_Mouth")"
    case "$val" in
        "") echo "Brobot $n: not reached"; return 1 ;;
        *"not found"*) echo "Brobot $n: its WireOS has no mouth"; return 1 ;;
    esac
    case "${*,,}" in
        shapes)  # each of the eight on its own, then back to the voice's
            echo "Brobot $n: rest, MBP, FV, AA, EE, OH, L, TH"
            for val in 0 1 2 3 4 5 6 7 -1; do
                curl -s -m 6 "$web/consolevarset?key=ProcFace_MouthShape&value=$val" >/dev/null || { echo "Brobot $n: not reached"; return 1; }
                [ "$val" = -1 ] || sleep 1.5
            done ;;
        on|off)
            [ "${1,,}" = on ] && val=1 || val=0
            case "$(curl -s -m 6 "$web/consolevarset?key=ProcFace_Mouth&value=$val")" in
                true*) echo "Brobot $n: mouth on" ;;
                false*) echo "Brobot $n: mouth off" ;;
                *) echo "Brobot $n: not reached"; return 1 ;;
            esac ;;
        *)
            serial="$(_gopod_robot_serial "ESN0$n")"; web="$GOPOD_WIREPOD_BASE_URL/api-sdk"
            curl -s -m 20 "$web/assume_behavior_control?serial=$serial&priority=high" >/dev/null || { echo "Brobot $n: Wire-Pod isn't answering"; return 1; }
            sleep 1
            val="$(curl -s -m 60 -G "$web/say_text" --data-urlencode "serial=$serial" --data-urlencode "text=${*:-One, two, three. Testing the mouth. Four, five, six.}")"
            curl -s -m 10 "$web/release_behavior_control?serial=$serial" >/dev/null
            echo "Brobot $n: said it ($val)" ;;
    esac
}

# gopower - the performance profile: normal|balanced|high [1|2]
gopower() {
    local want="$1" which="${2:-1 2}" n ip f
    case "$want" in normal) f=0 ;; balanced) f=1 ;; high) f=2 ;; "") f="" ;; *) echo "usage: gopower normal|balanced|high [1|2]"; return 1 ;; esac
    for n in $which; do
        ip="$(_gopod_robot_ip "$n")"
        if [ -z "$ip" ]; then echo "Brobot $n: not in Wire-Pod's robot list"; continue; fi
        case "$(_gopod_robot_os "$ip")" in
            wireos) echo "Brobot $n: WireOS - the power profile is a 1.6 rebuild setting, skipped"; continue ;;
            "") echo "Brobot $n: not reached"; continue ;;
        esac
        if [ -n "$f" ]; then curl -s -m 20 -o /dev/null "http://$ip:8080/api/mods/FreqChange/set?freq=$f"; fi
        case "$(curl -s -m 8 "http://$ip:8080/api/mods/FreqChange/get")" in
            0) echo "Brobot $n: normal (533 MHz)" ;; 1) echo "Brobot $n: balanced (729 MHz)" ;; 2) echo "Brobot $n: high (1.26 GHz)" ;; *) echo "Brobot $n: no answer" ;;
        esac
    done
    if [ -n "$f" ]; then echo "No reboot needed - ok to continue."; fi
}

# duo-reboot - the first few minutes: it waits until GOPOD is ready (warmed up, no other run), then plays the
# Duo Reboot song (13_duo_reboot): the guards' security sweep, both Brobots rebooted from 0 together (the
# Cozmos sing the 2001 opening, the cubes wave 2 rounds), Brobots
# Ready once both are back (it starts with the wake); then the duo weather (the weather asked of both
# Brobots), once; then nothing - auto-play starts the game. The song not played: no weather.
duo-reboot() { _stamped _duo_reboot; }
# brobots-reboot-ready - the same wait, then Brobots Reboot Ready (14_brobots_reboot_ready): the sweep, both Brobots
# rebooted from 0 together (their GOPOD WireOS boot), Brobots Ready once both are back; no Cozmos, no weather.
brobots-reboot-ready() { _stamped _duo_reboot brobots_reboot_ready "Brobots Reboot Ready"; }
_duo_reboot() {  # [song id] [its name] - Duo Reboot, then the duo weather, when none is given
    local song="${1:-duo_reboot}" name="${2:-Duo Reboot}" i phase
    local log="/tmp/${song}_live.log"
    for i in $(seq 1 120); do  # up to 10 minutes: just restarted, it warms up first
        phase="$(curl -s -m 10 --data "action=status" "$GOPOD_WIREPOD_BASE_URL/api-sdk/gopod_run" | python3 -c 'import json,sys; print(json.load(sys.stdin).get("phase",""))' 2>/dev/null)"
        [ "$phase" = ready ] && break
        [ "$i" = 1 ] && echo "GOPOD: ${phase:-not reached} - waiting until it's ready"
        sleep 5
    done
    [ "$phase" = ready ] || { echo "$name: GOPOD not ready after 10 minutes (${phase:-not reached})"; return 1; }
    if [ "$song" = duo_reboot ]; then echo "$name: playing (security sweep, both Brobots rebooted while the Cozmos sing, Brobots Ready)"
    else echo "$name: playing (security sweep, both Brobots rebooted, Brobots Ready)"; fi
    ( [ -f "$HOME/.gopod_alias_lib/local_config.sh" ] && source "$HOME/.gopod_alias_lib/local_config.sh"
      cd $GOPOD_ROOT/goverlord/runtime/songs/tools &&
      GOPOD_ALLOW_LIVE_ROBOT_SPEECH=1 GOPOD_CHAT_INTRO_SPOKEN=1 GOPOD_GOLDEN_SONG_ID="$song" \
        python3 -u golden_song_runner_001.py < /dev/null > "$log" 2>&1 )
    local rc=$?
    grep -o 'GOLDEN_REBOOT .*' "$log"
    if [ "$rc" != 0 ] || ! grep -q '"stopped_early": false' "$log"; then  # played to its end, or no weather
        [ "$rc" -gt 128 ] && echo "$name: the song was stopped from outside (signal $((rc - 128)))"
        echo "$name: didn't play to its end - $(grep -m1 -o 'GOLDEN_REFUSED.*\|GOLDEN_STOP.*' "$log" | cut -c1-160)"
        echo "  the log: $log"; return 1
    fi
    echo "$name: done"
    [ "$song" = duo_reboot ] || return 0
    curl -s -m 20 -o /dev/null --data-urlencode "serial=all" --data-urlencode "text=What's the weather?" \
        "$GOPOD_WIREPOD_BASE_URL/api-sdk/gopod_typed_input" && echo "duo weather: asked of both Brobots" ||
        { echo "duo weather: GOPOD not reached"; return 1; }
}

# goinit - a session's start: gorepo, gopower balanced, gofps, wpr 2
goinit() {
    cd ~/crushn8r_git/GOPOD || return 1
    gopower balanced
    gofps
    wpr 2
}

_GOPOD_HOCKEY_PY=~/miniforge3/envs/gopod-coral39/bin/python
_GOPOD_HOCKEY=$GOPOD_ROOT/goverlord/wire_pod_overlay/chipper/gopod_probes/tools/gopod_vr_air_hockey.py
_GOPOD_STAGE_DIR=~/crushn8r_git/gopod_notes/stage
_GOPOD_VR_CORE=$GOPOD_ROOT/goverlord/wire_pod_overlay/chipper/gopod_probes/tools/gopod_vr_core.py
_GOPOD_VR_STAGE=$GOPOD_ROOT/goverlord/wire_pod_overlay/chipper/gopod_probes/tools/gopod_vr_stage.py

# gosnap - one overhead picture of the stage
gosnap() {
  mkdir -p "$_GOPOD_STAGE_DIR"
  local out="$_GOPOD_STAGE_DIR/snap_$(date +%Y%m%d_%H%M%S).jpg"
  "$_GOPOD_HOCKEY_PY" -I - "$_GOPOD_VR_CORE" "$out" 2>/dev/null <<'PYEOF'
import importlib.util, sys, cv2
spec = importlib.util.spec_from_file_location("core", sys.argv[1])
m = importlib.util.module_from_spec(spec); spec.loader.exec_module(m)
cap = m.open_camera()
img = m.one_frame(cap)
cap.release()
print("stage snapshot: " + sys.argv[2] if img is not None and cv2.imwrite(sys.argv[2], img) else "no picture - is the RunCam plugged in?")
PYEOF
}

# gostage-cam - the RunCam's live picture in a window, to aim the camera (q closes it)
gostage-cam() {
  local cam
  cam=$(ls /dev/v4l/by-id/usb-Wasintek_Wasintek_camera_*-video-index0 2>/dev/null | head -1)
  [ -z "$cam" ] && { echo "no RunCam found"; return 1; }
  ffplay -loglevel quiet -window_title "GOPOD stage camera" -f v4l2 -input_format mjpeg -video_size 1920x1080 -vf scale=960:540 "$cam"
}

# gostage - each Brobot off his charger to his place beside the cube, then they stay there facing forward (Ctrl-C ends): [1|2] one alone; x [1|2] - the X-pass, one Brobot across to beside the cube, pictures at each stop; stay - no driving, held where they are, kept facing forward - drives the robots
gostage() {
  case "$1" in
    1) "$_GOPOD_HOCKEY_PY" "$_GOPOD_VR_STAGE" --go --only "Brobot 1" ;;
    2) "$_GOPOD_HOCKEY_PY" "$_GOPOD_VR_STAGE" --go --only "Brobot 2" ;;
    stay) "$_GOPOD_HOCKEY_PY" "$_GOPOD_VR_STAGE" --stay ;;
    x) mkdir -p "$_GOPOD_STAGE_DIR"; "$_GOPOD_HOCKEY_PY" "$_GOPOD_VR_STAGE" --xpass --only "Brobot ${2:-1}" --pics "$_GOPOD_STAGE_DIR/xpass" ;;
    *) "$_GOPOD_HOCKEY_PY" "$_GOPOD_VR_STAGE" --go ;;
  esac
}

# gostage-see - each Brobot by his marker (Brobot 1 red, Brobot 2 blue), and his spot on stage - no robot touched
gostage-see() {
  mkdir -p "$_GOPOD_STAGE_DIR"
  "$_GOPOD_HOCKEY_PY" "$_GOPOD_VR_STAGE" --out "$_GOPOD_STAGE_DIR/see_$(date +%Y%m%d_%H%M%S).jpg"
}

# gohockey-cal - find the ruler and the track again, then stop
gohockey-cal() {
  "$_GOPOD_HOCKEY_PY" "$_GOPOD_HOCKEY" --recalibrate --lock-only
}

# gohockey-part - one part of the game alone: 1|2|3 [2]
gohockey-part() {
  local part="$1" who="Brobot 1"
  [ "$2" = "2" ] && who="Brobot 2"
  case "$part" in 1|2|3) ;; *) echo "usage: gohockey-part 1|2|3 [2]"; return 1 ;; esac
  "$_GOPOD_HOCKEY_PY" "$_GOPOD_HOCKEY" --player "$who" --part "$part"
}

# gohockey-rec - the whole game saved to a video: [2]
gohockey-rec() {
  local who="Brobot 1"
  [ "$1" = "2" ] && who="Brobot 2"
  mkdir -p "$_GOPOD_STAGE_DIR"
  local out="$_GOPOD_STAGE_DIR/hockey_$(date +%Y%m%d_%H%M%S).mp4"
  "$_GOPOD_HOCKEY_PY" "$_GOPOD_HOCKEY" --player "$who" --out "$out" && echo "saved: $out"
}

# gohost - which machine runs the show's Wire-Pod: jetson | laptop; no word shows which runs now (one Wire-Pod per network)
GOPOD_LAPTOP_SSH="${GOPOD_LAPTOP_SSH:-gopod-laptop}"
gohost() {
  case "$1" in
    laptop)
      sudo systemctl disable --now wire-pod || return 1
      echo laptop > ~/.gopod_host
      ssh -t "$GOPOD_LAPTOP_SSH" 'sudo systemctl enable --now wire-pod' || { echo "the laptop didn't start - gohost jetson puts the show back here"; return 1; }
      ;;
    jetson)
      ssh -t "$GOPOD_LAPTOP_SSH" 'sudo systemctl disable --now wire-pod' || echo "the laptop wasn't reached - check it's off before going on"
      rm -f ~/.gopod_host
      sudo systemctl enable --now wire-pod || return 1
      ;;
    "") ;;
    *) echo "usage: gohost [jetson|laptop]"; return 1 ;;
  esac
  echo "Jetson Wire-Pod: $(systemctl is-active wire-pod)"
  local l; l="$(ssh -o ConnectTimeout=8 "$GOPOD_LAPTOP_SSH" 'systemctl is-active wire-pod; true' 2>/dev/null)"
  echo "Laptop Wire-Pod: ${l:-not reached}"
}

# _robot_say <robot> <text> - a Cozmo or a Scout says it now, the way it says a chat answer: in the voice of
# whoever wears it (GOPOD's gopod_robot_say; "{me}": the wearer's name)
_robot_say() {
  local out i gone="_ROBOT_GONE_${1// /_}"
  for i in $(seq 1 30); do  # GOPOD just restarted: it answers within a minute
    out="$(curl -s -m 180 --data-urlencode "robot=$1" --data-urlencode "text=$2" "$GOPOD_WIREPOD_BASE_URL/api-sdk/gopod_robot_say")" && break
    [ "$i" = 1 ] && echo "$1: waiting for GOPOD..."; sleep 2
  done
  # Not found yet (just restarted, or dropped off): wait up to a minute for it - unless it was
  # already waited for in the last 2 minutes, so a robot that's off doesn't hold every line up.
  if [[ "$out" == *"isn't found"* ]] && [ $(( $(date +%s) - ${!gone:-0} )) -gt 120 ]; then
    echo "$1: waiting for it to be found..."
    for i in $(seq 1 20); do
      sleep 3
      out="$(curl -s -m 180 --data-urlencode "robot=$1" --data-urlencode "text=$2" "$GOPOD_WIREPOD_BASE_URL/api-sdk/gopod_robot_say")"
      [[ "$out" == *"isn't found"* ]] || break
    done
    [[ "$out" == *"isn't found"* ]] && printf -v "$gone" '%s' "$(date +%s)"
  fi
  [ "$out" = said ] && { unset "$gone"; echo "$1: said \"$2\""; } || { echo "$1: not said - ${out:-GOPOD not reached}"; return 1; }
}
_GOPOD_SCOUT_TOOLS="$GOPOD_ROOT/goverlord/wire_pod_overlay/chipper/gopod_probes/tools/scouts"

# Scouts (security guards): danger sound on Scout 1, then Scout 2
scoutdanger() {
  local w="$GOPOD_ROOT/goverlord/wire_pod_overlay/chipper/sounds/danger-will-robinson.wav"
  python3 "$_GOPOD_SCOUT_TOOLS/scout_play.py" "$GOPOD_SCOUT_PNFH_HOST" "$w" && python3 "$_GOPOD_SCOUT_TOOLS/scout_play.py" "$GOPOD_SCOUT_PNFT_HOST" "$w"
}

# Scouts: Scout 1 says "Test 1 2 3.", then Scout 2 says "Test 4 5 6." - in their guards' voices
scoutvoices() {
  _robot_say "Scout 1" "Test 1 2 3."; _robot_say "Scout 2" "Test 4 5 6."
}

# Scouts: record both mics at once (default 10 s) into ~/.gopod_alias_lib/scouts/recordings/
scoutmic() {
  local d="$HOME/.gopod_alias_lib/scouts"
  mkdir -p "$d" && (cd "$d" && python3 "$_GOPOD_SCOUT_TOOLS/scout_record.py" "${1:-10}" "$GOPOD_SCOUT_PNFH_HOST=pnfh" "$GOPOD_SCOUT_PNFT_HOST=pnft")
}

# Cozmos (interns' bodies): Cozmo 1 = Git Repo (white, on the T95), Cozmo 2 = Cache PYC (silver, on the laptop).
# cozmo11 nod / cozmo12 arm lift / cozmo13 "Test 1 2 3" - Cozmo 1
# cozmo21 nod / cozmo22 arm lift / cozmo23 "Test 4 5 6" - Cozmo 2
_cozmo_host() { [ "$1" = 1 ] && echo "$GOPOD_COZMO_GIT_REPO_HOST" || echo "$GOPOD_COZMO_CACHE_PYC_HOST"; }
# one shared connection per bridge, the songs' own (golden_song_runner_001.py): a new login costs the T95 over a second
_cozmo_ssh_opts="-o BatchMode=yes -o ConnectTimeout=8 -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null -o LogLevel=ERROR -o ControlMaster=auto -o ControlPath=/tmp/gopod_cozmo_ssh_%C -o ControlPersist=600 -o ServerAliveInterval=5"
# Each Cozmo's bridge keeps its stay-connected helper (cozmo_keep.py, GOPOD's own tool) - the
# aliases go through it, so they never fight GOPOD for the Cozmo; no helper running, it connects itself.
_cozmo_tool="$GOPOD_ROOT/goverlord/wire_pod_overlay/chipper/gopod_probes/tools/cozmos/cozmo_keep.py"
# a bridge that restarted leaves a dead shared connection behind: dropped, and tried once more
_cozmo_put() { _cozmo_put_once "$1" || { ssh $_cozmo_ssh_opts -O exit "$1" 2>/dev/null; _cozmo_put_once "$1"; }; }
_cozmo_put_once() { ssh $_cozmo_ssh_opts "$1" "mkdir -p .gopod_cozmo && cat > .gopod_cozmo/cozmo_keep.py.new && (cmp -s .gopod_cozmo/cozmo_keep.py.new .gopod_cozmo/cozmo_keep.py && rm .gopod_cozmo/cozmo_keep.py.new || mv .gopod_cozmo/cozmo_keep.py.new .gopod_cozmo/cozmo_keep.py)" < "$_cozmo_tool"; }
_cozmo_move() {
  local h; h="$(_cozmo_host "$1")"
  _cozmo_put "$h" 2>/dev/null && ssh $_cozmo_ssh_opts "$h" "python3 .gopod_cozmo/cozmo_keep.py $2" 2>&1 | grep COZMO_ | sed "s/^/Cozmo $1: /" || echo "Cozmo $1: not reached"
}
cozmo11() { _cozmo_move 1 nod; }
cozmo12() { _cozmo_move 1 arm; }
cozmo13() { _robot_say "Cozmo 1" "Test 1 2 3."; }
cozmo21() { _cozmo_move 2 nod; }
cozmo22() { _cozmo_move 2 arm; }
cozmo23() { _robot_say "Cozmo 2" "Test 4 5 6."; }

# The robots' runs: one step or many, in the order typed - "[N] [step]", N left out is 1.
#   cozmo1 2 nods        cozmo2 wake 1 sleep 2 nods 1 sleep 1 arm lift 1 sleep 1 audio        scouts wake 1 sleep 1 audio
# Steps: wake | nods | arms (arm lifts) | sleeps (seconds) | audio ("Hello! I am <persona name>!"). Nothing typed = the full run.
# A Cozmo's eyes: any look the helper has - "cozmo1 happy", "cozmos 5 sleepy" (N seconds, 10 if none), then neutral. Its wake
# call looks excited; a full run ends happy. "cozmos mouth" shows the mouth's eight shapes.
# A Cozmo's GOPOD clips (animation_vocab.json's GOPOD- names): "cozmo1 GOPOD-happy", "cozmos 2 GOPOD-groan" - each the
# Cozmo app's own clip and its sound; GOPOD-dizzy, GOPOD-laugh, GOPOD-groan, GOPOD-happy, GOPOD-huh, GOPOD-snore.
# Letting go of the robots for their phone apps, and taking them back: robots-all / robots-cozmos / ... capture | release.
# The nod and arm values are the wave call's (07_wave_call/knobs.json "moves" - phcal's golden ones).
_robot_run() {  # <cozmo|scout> <1|2> [steps]
  local kind="$1" n="$2" label="${1^} $2" steps="wake|sleep|audio" full="wake 1 sleep 1 audio" looks="" count="" w i
  shift 2
  local clips=""
  if [ "$kind" = cozmo ]; then clips="$(_cozmo_clips)"; looks="$(python3 "$_cozmo_tool" looks 2>/dev/null)"; steps="wake|nod|arm|sleep|audio|mouth|explore|feed|meal|stop|home|seecube|docklook|dockstep|dock|meals${looks:+|${looks// /|}}"; full="wake 1 sleep 2 nods 1 sleep 1 arm 1 sleep 1 audio${looks:+ 10 happy}"; fi
  [ $# -eq 0 ] && set -- $full
  local -a todo=()
  for w in "$@"; do  # every word is checked before anything moves
    w="${w,,}"
    case "$w" in
      lift|lifts|call|play) continue ;;  # "arm lift", "wake call", "audio play"
      nods|arms|sleeps|audios) w="${w%s}" ;;
      second|seconds) w=sleep ;;
    esac
    if [[ "$w" =~ ^[0-9]+([.][0-9]+)?$ ]]; then count="$w"; continue; fi
    if [[ " $looks " == *" $w "* ]]; then todo+=("${count:-10} $w"); count=""; continue; fi
    count="${count:-1}"
    if [[ " ${clips,,} " == *" $w "* ]] && [[ "$count" =~ ^[0-9]+$ ]]; then todo+=("$count $w"); count=""; continue; fi
    if [[ ! "|$steps|" == *"|$w|"* ]] || { [ "$w" != sleep ] && [[ ! "$count" =~ ^[0-9]+$ ]]; }; then
      echo "$label: don't know \"$count $w\" - nothing done. Steps: [N] ${steps//|/, }${clips:+, ${clips// /, }}"; return 1
    fi
    todo+=("$count $w"); count=""
  done
  for w in "${todo[@]}"; do
    count="${w% *}"; w="${w#* }"
    if [ "$w" = sleep ]; then echo "$label: sleep $count s"; sleep "$count"; continue; fi
    if [[ " $looks " == *" $w "* ]]; then _cozmo_look "$n" "$w" "$count" || return 1; continue; fi
    if [[ " ${clips,,} " == *" $w "* ]]; then for ((i = 0; i < count; i++)); do _cozmo_clip "$n" "GOPOD-${w#gopod-}" || return 1; done; continue; fi
    if [ "$w" = explore ] || [ "$w" = feed ] || [ "$w" = meal ]; then _cozmo_step "$n" "$w" "$count" || return 1; continue; fi  # its number: seconds
    for ((i = 0; i < count; i++)); do "_${kind}_step" "$n" "$w" || return 1; done
  done
}

_cozmo_clips() {  # every GOPOD clip a Cozmo has (animation_vocab.json)
  python3 -c 'import json, sys; print(" ".join(t["name"] for t in json.load(open(sys.argv[1]))["tokens"] if t["name"].startswith("GOPOD-") and t.get("cozmo_clip")))' \
    "$GOPOD_ROOT/goverlord/wire_pod_overlay/chipper/animation_vocab.json" 2>/dev/null
}
_cozmo_clip() {  # <1|2> <GOPOD-name> - the clip made ready on its bridge (its file and sound sent once), then played fully
  local h; h="$(_cozmo_host "$1")"
  _cozmo_put "$h" 2>/dev/null && _cozmo_fresh "$h" || { echo "Cozmo $1: its bridge isn't reached"; return 1; }
  (cd "$GOPOD_ROOT/goverlord/runtime/songs/tools" && python3 -B - "$1" "$2" <<'COZMO_CLIP'
import os, sys, time
sys.path.insert(0, os.getcwd())
import robot_commands_001 as rc
n, name = sys.argv[1:3]
bot = next((b for b in rc.robots() if b["name"] == f"Cozmo {n}"), None)
if bot is None:
    print(f"Cozmo {n}: not on the cards"); sys.exit(1)
ready, start = rc.ready_animation(bot, name), time.time()
done = rc._cozmo(bot, "anim", *rc.cozmo_clip(name)) if ready is None or ready.get("ok") else ready
print(f"Cozmo {n}: {name} " + (f"done, {time.time() - start:.1f} s" if done.get("ok") else "not done - " + done.get("error", "")))
sys.exit(0 if done.get("ok") else 1)
COZMO_CLIP
  )
}
_cozmo_look() {  # <1|2> <look> <seconds>
  local out; out="$(ssh -n $_cozmo_ssh_opts "$(_cozmo_host "$1")" "python3 .gopod_cozmo/cozmo_keep.py look $2 $3" 2>&1)"
  case "$out" in
    *_OK*) echo "Cozmo $1: $2 eyes, $3 s" ;;
    *) echo "Cozmo $1: $2 eyes not done (${out:-no answer})"; return 1 ;;
  esac
}

_cozmo_step() {  # <1|2> <wake|nod|arm|audio>
  local h out keep="python3 .gopod_cozmo/cozmo_keep.py" i; h="$(_cozmo_host "$1")"
  case "$2" in
    wake)  # its helper running and the Cozmo connected; a sleeping Cozmo needs a hand
      _cozmo_put "$h" 2>/dev/null || { echo "Cozmo $1: its bridge isn't reached"; return 1; }
      for i in 1 2 3 4 5 6; do
        out="$(ssh -n $_cozmo_ssh_opts "$h" "$keep status" 2>/dev/null)"
        case "$out" in
          *released*) echo "Cozmo $1: released to your phone - \"robots-cozmos capture\" takes it back"; return 1 ;;
          COZMO_UP*) echo "Cozmo $1: awake, ${out#COZMO_UP }"; _cozmo_look "$1" excitement 10; return 0 ;;
          COZMO_NO_HELPER*) ssh -n $_cozmo_ssh_opts "$h" "pgrep -f '[c]ozmo_keep.py serve' >/dev/null || (m=serve; cd .gopod_cozmo; setsid nohup python3 cozmo_keep.py \$m > keep.log 2>&1 < /dev/null &)" ;;
        esac
        sleep 5
      done
      echo "Cozmo $1: asleep - lift its arm up and down until its face shows the network screen, then run this again"; return 1 ;;
    nod|arm) out="$(ssh -n $_cozmo_ssh_opts "$h" "$keep ${2}1 $(_cozmo_golden "$2")" 2>&1)" ;;
    mouth) out="$(ssh -n $_cozmo_ssh_opts "$h" "$keep mouth" 2>&1)" ;;
    explore|feed|meal)  # on its own for N seconds (60 when no number); hungry, its cubes are food - a meal is 3 cubes.
      # feed: hungry now, whatever the hour - it explores until it has eaten every cube (feed_cubes); meal: a meal's cubes (bites)
      _cozmo_put "$h" 2>/dev/null && _cozmo_fresh "$h" || { echo "Cozmo $1: its bridge isn't reached"; return 1; }
      _cozmo_feed_voice "$1" "$h"
      for i in 1 2 3 4 5 6 7 8 9 10 11 12; do  # a helper just started again connects first
        [[ "$(ssh -n $_cozmo_ssh_opts "$h" "$keep status" 2>/dev/null)" == COZMO_UP* ]] && break
        sleep 3
      done
      [ "${3:-1}" = 1 ] && set -- "$1" "$2" 60
      if [ "$2" = feed ] || [ "$2" = meal ]; then  # it eats until full or its time is up, then the next Cozmo (cozmos feed)
        out="$(ssh -n $_cozmo_ssh_opts "$h" "$keep explore $(_cozmo_meals "$2")" 2>&1)"
        if [[ "$out" == *_OK* ]]; then  # a line per cube eaten, then home
          local all="${out##* hungry for }" ate=0 n home=""; all="${all%% *}"
          echo "Cozmo $1: hungry 1 of $all - exploring for a cube"
          while sleep 3; do
            out="$(ssh -n $_cozmo_ssh_opts "$h" "$keep explore_status" 2>&1)"
            n="${out##*, ate }"; n="${n%% *}"
            while [[ "$n" =~ ^[0-9]+$ ]] && [ "$ate" -lt "$n" ]; do
              ate=$((ate + 1)); echo "Cozmo $1: feed, done, ate cube $ate of $all"
              [ "$ate" -lt "$all" ] && echo "Cozmo $1: hungry $((ate + 1)) of $all - exploring for another cube"
            done
            [[ "$out" == *"going home"* && -z "$home" ]] && { home=1; echo "Cozmo $1: gohome"; }
            [[ "$out" == *exploring* || "$out" == *"going home"* ]] || break
          done
          [ -z "$home" ] && [[ "$out" == *home* ]] && echo "Cozmo $1: gohome"
          case "$out" in
            *"done, home"*) echo "Cozmo $1: home" ;;
            *"near home"*) echo "Cozmo $1: near home - it didn't find the charger, set it on" ;;
            *stopped*) echo "Cozmo $1: stopped where it is" ;;
          esac
          [ "$ate" -lt "$all" ] && echo "Cozmo $1: $((all - ate)) cube(s) never showed up - asleep or a flat battery (a tap wakes one)"
          return 0
        fi
      else out="$(ssh -n $_cozmo_ssh_opts "$h" "$keep explore $3 $(_cozmo_meals)" 2>&1)"; fi ;;
    stop) out="$(ssh -n $_cozmo_ssh_opts "$h" "$keep explore_stop" 2>&1)" ;;  # it stops where it is
    home) echo "Cozmo $1: gohome"; out="$(ssh -n $_cozmo_ssh_opts "$h" "$keep home" 2>&1)" ;;  # it goes back onto its charger
    seecube) _cozmo_put "$h" 2>/dev/null && _cozmo_fresh "$h"; out="$(ssh -n $_cozmo_ssh_opts "$h" "$keep seecube" 2>&1)" ;;  # its camera: is a lit cube in sight (no moving)
    meals) _cozmo_put "$h" 2>/dev/null; out="$(ssh -n $_cozmo_ssh_opts "$h" "$keep meals $(_cozmo_meals)" 2>&1)" ;;
    docklook) _cozmo_put "$h" 2>/dev/null && _cozmo_fresh "$h"; out="$(ssh -n $_cozmo_ssh_opts "$h" "$keep docklook" 2>&1)" ;;  # its camera: is its charger's icon in sight (no wheels)
    dockstep) _cozmo_put "$h" 2>/dev/null && _cozmo_fresh "$h"; out="$(ssh -n $_cozmo_ssh_opts "$h" "$keep dockstep ${3:-1}" 2>&1)" ;;  # one look and its move, no backing on
    dock)  # placed in front of its charger, facing it more or less: it lines up, backs on, sleeps
      _cozmo_put "$h" 2>/dev/null && _cozmo_fresh "$h"; echo "Cozmo $1: docking - up to 2 minutes"
      out="$(ssh -n $_cozmo_ssh_opts "$h" "$keep dock ${3:-}" 2>&1)" ;;  # dock aim: no steps aside
    release)
      _cozmo_put "$h" 2>/dev/null && _cozmo_fresh "$h" && out="$(ssh -n $_cozmo_ssh_opts "$h" "$keep release" 2>/dev/null)" || { echo "Cozmo $1: its bridge isn't reached"; return 1; }
      for i in 1 2 3 4 5 6 7 8; do
        sleep 1
        if [[ "$(ssh -n $_cozmo_ssh_opts "$h" "$keep status" 2>/dev/null)" == *released* ]]; then
          # its bridge leaves the Cozmo's Wi-Fi too (a Cozmo takes one controller: the app waits while a bridge is on it); capture joins it again
          ssh -n $_cozmo_ssh_opts "$h" "nmcli -t -f NAME,DEVICE con show --active | sed -n 's/^[Cc]ozmo[^:]*:\\(.*\\)\$/\\1/p' | while read -r d; do nmcli dev disconnect \"\$d\"; done" >/dev/null 2>&1
          if ssh -n $_cozmo_ssh_opts "$h" "nmcli -t -f NAME con show --active | grep -qi '^cozmo'" 2>/dev/null; then
            echo "Cozmo $1: released, but its bridge is still on its Wi-Fi - the app may not get past Wi-Fi"; return 1
          fi
          echo "Cozmo $1: released, its bridge off its Wi-Fi - join its Wi-Fi on your phone and open the Cozmo app. After: close the app, then robots-cozmos capture"; return 0
        fi
      done
      echo "Cozmo $1: not released (${out:-no answer})"; return 1 ;;
    capture)  # back with GOPOD: the helper running, the Cozmo's Wi-Fi joined again, the Cozmo connected, its eyes on
      _cozmo_put "$h" 2>/dev/null || { echo "Cozmo $1: its bridge isn't reached"; return 1; }
      ssh -n $_cozmo_ssh_opts "$h" "$keep back" >/dev/null 2>&1
      _cozmo_fresh "$h"
      echo "Cozmo $1: looking for it, up to a minute"
      for i in 1 2 3 4 5 6 7 8 9 10 11 12; do
        out="$(ssh -n $_cozmo_ssh_opts "$h" "$keep status" 2>/dev/null)"
        [[ "$out" == COZMO_UP* ]] && { echo "Cozmo $1: captured, ${out#COZMO_UP }"; _cozmo_look "$1" excitement 10; return; }
        _cozmo_join "$h"
        sleep 4
      done
      echo "Cozmo $1: not found - set it on its charger to wake it, lift its arm up and down until its face shows the network screen, and close the phone's Cozmo app. Then robots-cozmos capture again"; return 1 ;;
    audio) if _robot_say "Cozmo $1" "Hello, I am {me}." >/dev/null; then echo "Cozmo $1: audio"; return 0; fi; out="not said" ;;
  esac
  case "$out" in
    *_OK*) echo "Cozmo $1: $2, ${out#*_OK }" ;;
    *) echo "Cozmo $1: $2 not done (${out:-no answer})"; return 1 ;;
  esac
}

# _cozmo_feed_lines <1|2> - the hungry words (global_knobs.json moves.explore.say) in the voice of whoever
# wears the Cozmo (their persona card): GOPOD makes them (gopod_robot_line), each once, kept.
# ~/.gopod_alias_lib/cozmos/feed/cozmo<N>_<word>.wav, its mouth shapes in .mouth
_cozmo_feed_lines() {
  local d="$HOME/.gopod_alias_lib/cozmos/feed" word text hdr
  mkdir -p "$d"; rm -f "$d"/cozmo"$1"_*
  while IFS=$'\t' read -r word text; do
    hdr="$(mktemp)"
    if curl -s -f -m 120 -D "$hdr" -o "$d/cozmo$1_$word.wav" --data-urlencode "robot=Cozmo $1" --data-urlencode "text=$text" \
        "$GOPOD_WIREPOD_BASE_URL/api-sdk/gopod_robot_line"; then
      sed -n 's/^[Xx]-[Gg]opod-[Mm]outh: *//p' "$hdr" | tr -d '\r' > "$d/cozmo$1_$word.mouth"
    else
      rm -f "$d/cozmo$1_$word.wav"; echo "Cozmo $1: no \"$text\" line - is GOPOD running?" >&2
    fi
    rm -f "$hdr"
  done < <(python3 -c 'import json,sys; [print(k, v, sep="\t") for k, v in json.load(open(sys.argv[1]))["moves"]["explore"]["say"].items()]' \
    "$GOPOD_ROOT/goverlord/runtime/songs/global_knobs.json")
}
# _cozmo_feed_voice <1|2> <bridge> - the hungry words to its bridge: voice/feed_<word>.wav (+ .mouth)
_cozmo_feed_voice() {
  local d="$HOME/.gopod_alias_lib/cozmos/feed"
  _cozmo_feed_lines "$1"
  ls "$d"/cozmo"$1"_*.wav >/dev/null 2>&1 || return 0
  tar -C "$d" -cf - $(cd "$d" && ls cozmo"$1"_*) | ssh $_cozmo_ssh_opts "$2" "mkdir -p .gopod_cozmo/voice && cd .gopod_cozmo/voice && tar -xf - && for f in cozmo$1_*; do mv -f \$f feed_\${f#cozmo$1_}; done" 2>/dev/null
}

_cozmo_join() {  # <bridge> - joins the Cozmo's Wi-Fi if it dropped off (a bridge that may not, joins by itself when it sees it)
  ssh -n $_cozmo_ssh_opts "$1" "nmcli -t -f NAME,AUTOCONNECT,ACTIVE con show | sed -n 's/^\\([Cc]ozmo.*\\):yes:no\$/\\1/p' | while read -r c; do nmcli dev wifi rescan; sleep 2; nmcli -w 15 con up \"\$c\"; done" >/dev/null 2>&1
}

_cozmo_fresh() {  # <bridge> - its running helper is the file there, else started again from it - once it has finished what it's doing (a line it's saying, say)
  ssh -n $_cozmo_ssh_opts "$1" "cd .gopod_cozmo && now=\$(md5sum < cozmo_keep.py) && if ! pgrep -f '[c]ozmo_keep.py serve' >/dev/null || [ \"\$now\" != \"\$(cat running.md5 2>/dev/null)\" ]; then pgrep -f '[c]ozmo_keep.py serve' >/dev/null && timeout 130 python3 cozmo_keep.py status >/dev/null 2>&1; pkill -f '[c]ozmo_keep.py serve'; echo \"\$now\" > running.md5; m=serve; setsid nohup python3 cozmo_keep.py \$m > keep.log 2>&1 < /dev/null & fi" 2>/dev/null
}

_cozmo_meals() {  # its meal hours and bites to a meal (global_knobs.json, moves.explore); feed: seconds first, cubes last
  # (feed_cubes; meal: bites)
  python3 -c '
import json, sys
m = json.load(open(sys.argv[1]))["moves"]["explore"]
if sys.argv[2:]:
    print(m["feed_seconds"], m["meal_hours"], m["bites"], m["bites"] if sys.argv[2] == "meal" else m["feed_cubes"])
else:
    print(m["meal_hours"], m["bites"])' "$GOPOD_ROOT/goverlord/runtime/songs/global_knobs.json" "$@"
}

_cozmo_golden() {  # the wave call's "speed hold" for nod or arm
  python3 -c '
import json, sys
m = json.load(open(sys.argv[1]))["moves"][{"nod": "nod", "arm": "arm_cue"}[sys.argv[2]]]
print(m["speed"], m["hold_seconds"])' "$GOPOD_ROOT/goverlord/runtime/songs/07_wave_call/knobs.json" "$1"
}

_scout_step() {  # <1|2> <wake|audio|release|capture>
  local h="$GOPOD_SCOUT_PNFH_HOST" i out
  if [ "$1" = 2 ]; then h="$GOPOD_SCOUT_PNFT_HOST"; fi
  if [ "$2" = release ] || [ "$2" = capture ]; then  # GOPOD lets go of it for its phone mode, or takes it back
    out="$(curl -s -m 20 --data-urlencode "robot=Scout $1" --data-urlencode "do=$2" "$GOPOD_WIREPOD_BASE_URL/api-sdk/gopod_robot_hold")"
    case "$out" in
      released) echo "Scout $1: released - put it in phone mode and use its app; \"robots-scouts capture\" takes it back" ;;
      captured) echo "Scout $1: captured - GOPOD speaks on it again" ;;
      "captured - not found yet") echo "Scout $1: captured - not on home Wi-Fi yet; GOPOD finds it when it's back" ;;
      *) echo "Scout $1: not done - ${out:-GOPOD not reached}"; return 1 ;;
    esac
    return 0
  fi
  if [ "$2" = wake ]; then  # on the network and its speaker's side answering
    for i in 1 2 3 4 5; do
      timeout 3 bash -c "exec 3<>/dev/tcp/$h/11311" 2>/dev/null && { echo "Scout $1: awake"; return 0; }
      sleep 2
    done
    echo "Scout $1: not on the network - switch it off and on, then run this again"; return 1
  fi
  if _robot_say "Scout $1" "Hello, I am {me}." >/dev/null; then echo "Scout $1: audio"; else echo "Scout $1: audio not done"; return 1; fi
}

cozmo1() { _robot_run cozmo 1 "$@"; }          # Git Repo
cozmo2() { _robot_run cozmo 2 "$@"; }          # Cache PYC
cozmos() { cozmo1 "$@"; cozmo2 "$@"; }         # one after the other
# cozmos-rattle [dizzy|sound] - both Cozmos at once: GOPOD-dizzy with the Bingo Test's rattle through their own
# speakers, started together (one helper command, anim <file> <clip> <cut> <length> -, the rattle on stdin; the
# song's own rattle file; GOPOD-dizzy's clip, cut and length from animation_vocab.json); dizzy or sound - that one alone. Each bridge gets the helper first.
cozmos-rattle() {
  case "${1:-both}" in both|dizzy|sound) ;; *) echo "cozmos-rattle [dizzy|sound]"; return 1 ;; esac
  local n h
  for n in 1 2; do h="$(_cozmo_host "$n")"; _cozmo_put "$h" 2>/dev/null && _cozmo_fresh "$h" || echo "Cozmo $n: its bridge isn't reached"; done
  (cd "$GOPOD_ROOT/goverlord/runtime/songs/tools" && python3 -B - "${1:-both}" <<'COZMOS_RATTLE'
import os, re, subprocess, sys, threading, time
sys.path.insert(0, os.getcwd())
import robot_commands_001 as rc
what = sys.argv[1]
wav = re.search(r'RATTLE_WAV_PATH = Path\(\s*"([^"]+)"', open("golden_song_runner_001.py").read()).group(1)
clip, cz = rc.cozmo_clip("GOPOD-dizzy"), rc.settings()["cozmos"]
tool = os.path.join(cz["remote_dir"], os.path.basename(cz["tool"]))
made = subprocess.run(["sox", wav, "-r", str(cz["sound_rate"]), "-c", "1", "-b", "16", "-t", "wav", "-"], capture_output=True, timeout=60).stdout
said, start = [], time.time()
def dizzy(bot):
    done = rc._cozmo(bot, "anim", *clip)
    said.append(f"{bot['name']}: GOPOD-dizzy {'done' if done['ok'] else 'not done - ' + done.get('error', '')} at {time.time() - start:.1f} s")
def both(bot):
    bridge = rc.address(bot)
    if not bridge:
        said.append(f"{bot['name']}: not played - no bridge in local_config"); return
    out = subprocess.run(rc.cozmo_ssh(bridge) + [f"python3 {tool} anim {' '.join(clip)} -"], input=made, capture_output=True, timeout=120)
    said.append(f"{bot['name']}: GOPOD-dizzy with the rattle {'done' if out.returncode == 0 else 'not done - ' + (out.stdout + out.stderr).decode(errors='replace').strip()[-120:]} at {time.time() - start:.1f} s")
def rattle(bot):
    bridge = rc.address(bot)
    if not bridge:
        said.append(f"{bot['name']}: rattle not played - no bridge in local_config"); return
    out = subprocess.run(rc.cozmo_ssh(bridge) + [f"python3 {tool} play"], input=made, capture_output=True, timeout=120)
    said.append(f"{bot['name']}: rattle {'played' if out.returncode == 0 else 'not played - ' + (out.stdout + out.stderr).decode(errors='replace').strip()[-120:]} at {time.time() - start:.1f} s")
jobs = [threading.Thread(target=f, args=(bot,)) for bot in rc.robots() if bot["body"] == "Cozmo"
        for f in ((dizzy,) if what == "dizzy" else (rattle,) if what == "sound" else (both,))]
for job in jobs: job.start()
for job in jobs: job.join()
print("\n".join(sorted(said)) or "no Cozmos on the cards")
COZMOS_RATTLE
)
}

# _stamped cmd [args] - runs it, each line it prints with the time it printed (12:34:56)
_stamped() {
  "$@" 2>&1 | while IFS= read -r line; do printf '%s %s\n' "$(date +%T)" "$line"; done
  return "${PIPESTATUS[0]}"
}

# goupdates [look] - every part of GOPOD checked for updates (each git copy in the home folder, GOPOD, pycozmo on
# the Cozmos, Blockly, Kokoro, Ollama and its models, SearXNG, the Edge TPU, WireOS on the Brobots), all reported,
# then each update asked y/n and put on; look: report only.
goupdates() {
  python3 "$GOPOD_ROOT/goverlord/wire_pod_overlay/chipper/gopod_probes/tools/updates_check_001.py" $([ "$1" = look ] && echo --look)
}

# wavecall [line-up] - the wave call (07_wave_call), live: the six robots nod 1 2 3 4 5 6 5 4 3 2 1, then lift
# their arms the same way; a Scout flashes its IR light on its beats. Line-up: robot then position, left to right
# (default 112233445566). The same run as "system-start wave-call" in the chat; "system-stop-runs" stops it.
wavecall() {
  GOPOD_LINEUP="${1:-112233445566}" bash "$GOPOD_ROOT/goverlord/wire_pod_overlay/chipper/gopod_probes/tools/start_wave_call_from_wirepod_intent_001.sh"
  echo "wave call started - its log: /tmp/wave_call_live.log"
}

# cubewave [rounds] - the 4 Cozmo cubes, a wave: each lit solid cyan in turn 1, 2, 3, 4; a pause; each off in
# turn; a pause; again (global_knobs.json moves.cubewave). Cozmo 1's cubes are first, then Cozmo 2's.
cubewave() { _stamped _cubewave "$@"; }
_cubewave() {
  local knobs step pause rounds h1 h2 n1 n2 i r c on
  knobs="$(python3 -c 'import json,sys; m=json.load(open(sys.argv[1]))["moves"]["cubewave"]; print(m["step_seconds"], m["pause_seconds"], m["rounds"])' "$GOPOD_ROOT/goverlord/runtime/songs/global_knobs.json")"
  read -r step pause rounds <<< "$knobs"; rounds="${1:-$rounds}"
  h1="$(_cozmo_host 1)"; h2="$(_cozmo_host 2)"
  _cozmo_put "$h1" 2>/dev/null && _cozmo_fresh "$h1"; _cozmo_put "$h2" 2>/dev/null && _cozmo_fresh "$h2"
  for i in 1 2 3 4 5 6 7 8 9 10 11 12; do  # a helper just started again connects first
    [[ "$(ssh -n $_cozmo_ssh_opts "$h1" "python3 .gopod_cozmo/cozmo_keep.py status" 2>/dev/null)" == COZMO_UP* ]] &&
      [[ "$(ssh -n $_cozmo_ssh_opts "$h2" "python3 .gopod_cozmo/cozmo_keep.py status" 2>/dev/null)" == COZMO_UP* ]] && break
    sleep 3
  done
  n1="$(ssh -n $_cozmo_ssh_opts "$h1" "python3 .gopod_cozmo/cozmo_keep.py cube count" 2>/dev/null)"; n1="${n1#COZMO_CUBE_OK }"; n1="${n1%% *}"
  n2="$(ssh -n $_cozmo_ssh_opts "$h2" "python3 .gopod_cozmo/cozmo_keep.py cube count" 2>/dev/null)"; n2="${n2#COZMO_CUBE_OK }"; n2="${n2%% *}"
  [[ "$n1" =~ ^[0-9]+$ ]] || n1=0; [[ "$n2" =~ ^[0-9]+$ ]] || n2=0
  echo "cubewave: $((n1 + n2)) cube(s) - Cozmo 1 has $n1, Cozmo 2 has $n2; $rounds rounds"
  [ $((n1 + n2)) -eq 0 ] && { echo "cubewave: no cubes reached"; return 1; }
  for r in $(seq 1 "$rounds"); do
    for on in on off; do
      for c in $(seq 1 $((n1 + n2))); do
        if [ "$c" -le "$n1" ]; then ssh -n $_cozmo_ssh_opts "$h1" "python3 .gopod_cozmo/cozmo_keep.py cube $c $on" >/dev/null 2>&1
        else ssh -n $_cozmo_ssh_opts "$h2" "python3 .gopod_cozmo/cozmo_keep.py cube $((c - n1)) $on" >/dev/null 2>&1; fi
        sleep "$step"
      done
      sleep "$pause"
    done
  done
  echo "cubewave: done"
}

# mealtime [1|2] [7|12|17] - a meal time now, Cozmo 1 then Cozmo 2 (or the one named), at that hour (7 when none):
# "Ding! Its 7am, breakfast meal time" (moves.explore.meal_call), then its meal: I'm hungry, straight forward off the
# charger, looking for food, cube 1 lights up, it goes to it and eats - yum yum; cubes 2 and 3 the same; home.
mealtime() { _stamped _mealtime "$@"; }
_mealtime() {
  local who="1 2" hour=7 a n line
  for a in "$@"; do case "$a" in 1|2) who="$a" ;; 7|12|17) hour="$a" ;; *) echo "mealtime [1|2] [7|12|17]"; return 1 ;; esac; done
  line="$(python3 -c '
import json, sys
m = json.load(open(sys.argv[1]))["moves"]["explore"]
h = int(sys.argv[2])
print(m["meal_call"].replace("{time}", "%d%s" % (h % 12 or 12, "am" if h < 12 else "pm")).replace("{meal}", m["meal_names"][sys.argv[2]]))' \
    "$GOPOD_ROOT/goverlord/runtime/songs/global_knobs.json" "$hour")" || return 1
  for n in $who; do
    _robot_say "Cozmo $n" "$line"
    "cozmo$n" meal || return 1
  done
}

# feedwords - Cozmo 1, then Cozmo 2, says the four feeding lines, the way it says a chat answer, without moving
feedwords() {
  local n word text
  for n in 1 2; do
    while IFS=$'\t' read -r word text; do _robot_say "Cozmo $n" "$text"; done < <(python3 -c 'import json,sys; [print(k, v, sep="\t") for k, v in json.load(open(sys.argv[1]))["moves"]["explore"]["say"].items()]' \
      "$GOPOD_ROOT/goverlord/runtime/songs/global_knobs.json")
  done
}

# vcube1 / vcube2 - Brobot 1's Vector cube 1 / Brobot 2's Vector cube 2: blip (alone: connects it, red then green) | flash | off | connect
_vcube() {  # <1|2> [mode]
  local mode="${2:-blip}" s out
  case "$mode" in blip|flash|off|connect) ;; *) echo "vcube$1 blip | flash | off | connect"; return 1 ;; esac
  s="$(_gopod_robot_serial "ESN0$1")"
  out="$(cd "$HOME/wire-pod" && timeout 90 "$_CUBE_BLIP_DIRECT_BIN" "$s" "$mode" 2>&1 | grep CUBE_BLIP_DIRECT)"
  case "$out" in
    *status=OK*) echo "Brobot $1, Vector cube $1: $mode done" ;;
    *) echo "Brobot $1, Vector cube $1: $mode not done (${out##*status=})"; return 1 ;;
  esac
}
# gohome - the Brobots go back to their chargers by themselves (Vector's own dock move; it works best with
# the charger in sight): gohome [1|2]; "gohome off [1|2]" drives off it.
_GOPOD_CHARGER_BIN="$GOPOD_ROOT/goverlord/wire_pod_overlay/chipper/gopod_probes/tools/direct_sdk_charger_001"
gohome() {
  local move=on which="1 2" n out w
  for w in "$@"; do case "$w" in 1|2) which="$w" ;; on|off) move="$w" ;; *) echo "gohome [1|2] - or gohome off [1|2]"; return 1 ;; esac; done
  for n in $which; do
    echo "Brobot $n: $([ "$move" = on ] && echo "going home to his charger" || echo "driving off his charger"), up to a minute"
    out="$(WIREPOD_HOME="$HOME/wire-pod" timeout 75 "$_GOPOD_CHARGER_BIN" "$move" "ESN0$n" 2>&1 | grep CHARGER)"
    case "$out" in
      *status=FAIL*) echo "Brobot $n: not done (${out##*status=FAIL:})" ;;
      *result=*) echo "Brobot $n: ${out##*result=}" ;;
      *) echo "Brobot $n: no answer" ;;
    esac
  done
  [ "$move" = on ] && [ "$which" = "1 2" ] && robots-all-sleep  # gohome (all): home, then every robot to sleep
}

# robots-all-sleep [hours] - every robot captured first (robots-all capture), then to sleep: the Brobots in Vector's own sleep on their chargers (his
# sleepy eyes peeking, snoring: his own snores come every 45 to 90 minutes, so the wait between is set to brobot_sleep.snore_wait_seconds (each robot his own)
# in 10_robots.json first, on his engine page, until his next reboot), nothing held - system-wake-all, or the hours (3.5 if none) running out, wakes them;
# the Cozmos head down, eyes shut, snoring like the Brobots (GOPOD-snore's sound in a sleeping Vector's bouts:
# cozmos.snore and brobot_sleep.snore_wait_seconds in 10_robots.json, each its own wait) until their next move or look. The Scouts have no
# sleep of their own; they stay as they are.
_GOPOD_SLEEP_BIN="$GOPOD_ROOT/goverlord/wire_pod_overlay/chipper/gopod_probes/tools/direct_sdk_robot_sleep_001"
_GOPOD_SLEEP_DIR="/tmp/gopod_sleep_all"
_gopod_sleep_tool() {  # the sleep tool, built again when its source is newer
  [ "$_GOPOD_SLEEP_BIN" -nt "$_GOPOD_SLEEP_BIN.go" ] || bash "${_GOPOD_SLEEP_BIN%/chipper/*}/build_direct_sdk_tool.sh" direct_sdk_robot_sleep_001 >/dev/null || return 1
  WIREPOD_HOME="$HOME/wire-pod" "$_GOPOD_SLEEP_BIN" "$1" "Brobot1:$(_gopod_robot_serial ESN01)" "Brobot2:$(_gopod_robot_serial ESN02)"
}
_brobots_snore_wait() {  # the wait between a sleeping Brobot's snores (brobot_sleep.snore_wait_seconds, his own), set before he sleeps
  local wait n ip k v
  for n in 1 2; do
    wait="$(python3 -c 'import json, sys; print(*json.load(open(sys.argv[1]))["brobot_sleep"]["snore_wait_seconds"]["Brobot " + sys.argv[2]])' \
      "$GOPOD_ROOT/goverlord/wire_pod_overlay/chipper/webroot/gopod_settings/10_robots.json" "$n" 2>/dev/null)"
    [ -n "$wait" ] || continue
    ip="$(_gopod_robot_ip "$n")"; ip="${ip%%:*}"
    for k in min max; do
      v="$(set -- $wait; [ "$k" = min ] && echo "$1" || echo "$2")"
      [[ "$(curl -s -m 6 "http://$ip:8888/consolevarset?key=SleepingStirSpacing_${k}_s&value=$v")" == "$v"* ]] ||
        { echo "Brobot $n: his snore wait not set (not reached)"; continue 2; }
    done
    echo "Brobot $n: snores every ${wait// / to } s"
  done
}
_gopod_sleep_timer_off() {  # the wake timer of an earlier robots-all-sleep, and any old hold, stopped
  [ -s "$_GOPOD_SLEEP_DIR/timer" ] && kill "$(cat "$_GOPOD_SLEEP_DIR/timer")" 2>/dev/null
  rm -f "$_GOPOD_SLEEP_DIR/timer" "$_GOPOD_SLEEP_DIR/signal"
  pkill -f "^$_GOPOD_SLEEP_BIN sleep"
}
robots-all-sleep() {
  local hours="${1:-3.5}" n h out keep="python3 .gopod_cozmo/cozmo_keep.py" i snore
  snore="$(python3 -c 'import json, sys; print(next(t["cozmo_clip"].split()[1] for t in json.load(open(sys.argv[1]))["tokens"] if t["name"] == "GOPOD-snore"))' \
    "$GOPOD_ROOT/goverlord/wire_pod_overlay/chipper/animation_vocab.json" 2>/dev/null)"
  [ -s "$HOME/.gopod_alias_lib/cozmos/anims/$snore.wav" ] || snore=""
  local how
  [[ "$hours" =~ ^[0-9]+([.][0-9]+)?$ ]] || { echo "robots-all-sleep [hours]"; return 1; }
  mkdir -p "$_GOPOD_SLEEP_DIR"; _gopod_sleep_timer_off
  robots-all capture  # every robot taken back first - from a phone app, or back on the network - then to sleep
  for n in 1 2; do _robot_profile_vector release "$n" >/dev/null; done  # GOPOD's hold let go: Vector's own sleep runs
  _brobots_snore_wait
  out="$(_gopod_sleep_tool own 2>&1)"
  for n in 1 2; do
    case "$out" in
      *"label=Brobot$n "*status=OK*) echo "Brobot $n: asleep - Vector's own sleep" ;;
      *) echo "Brobot $n: not asleep ($(grep "label=Brobot$n " <<< "$out" | sed 's/.*status=//'))" ;;
    esac
  done
  ( setsid nohup bash -c "sleep $(awk "BEGIN{print $hours*3600}"); rm -f '$_GOPOD_SLEEP_DIR/timer'; source '$HOME/.gopod_alias_lib/brobots.sh' >/dev/null 2>&1; system-wake-all" > "$_GOPOD_SLEEP_DIR/timer.log" 2>&1 < /dev/null & echo $! > "$_GOPOD_SLEEP_DIR/timer" )
  echo "Brobots: they wake in $hours hours, or on system-wake-all"
  for n in 1 2; do
    h="$(_cozmo_host "$n")"
    _cozmo_put "$h" 2>/dev/null && _cozmo_fresh "$h" || { echo "Cozmo $n: its bridge isn't reached"; continue; }
    for i in 1 2 3 4 5 6 7 8; do [[ "$(ssh -n $_cozmo_ssh_opts "$h" "$keep status" 2>/dev/null)" == COZMO_UP* ]] && break; sleep 4; done
    [ -n "$snore" ] && ssh $_cozmo_ssh_opts "$h" "mkdir -p .gopod_cozmo/anims && { test -s .gopod_cozmo/anims/$snore.wav || cat > .gopod_cozmo/anims/$snore.wav; }" \
      < "$HOME/.gopod_alias_lib/cozmos/anims/$snore.wav"
    how="$(python3 -c 'import json, sys; d = json.load(open(sys.argv[1])); print(json.dumps(dict(d["cozmos"]["snore"], wait=d["brobot_sleep"]["snore_wait_seconds"]["Cozmo " + sys.argv[2]]), separators=(",", ":")))' \
      "$GOPOD_ROOT/goverlord/wire_pod_overlay/chipper/webroot/gopod_settings/10_robots.json" "$n" 2>/dev/null)"  # how it snores, a sleeping Vector's way, its own wait
    out="$(ssh -n $_cozmo_ssh_opts "$h" "$keep sleep $snore${snore:+${how:+ '$how'}}" 2>&1)"
    case "$out" in
      *SLEEP_OK*) echo "Cozmo $n: asleep${snore:+, snoring}, ${out#*_OK }" ;;
      *) echo "Cozmo $n: not asleep (${out:-no answer})" ;;
    esac
  done
  echo "Scouts: they have no sleep of their own - left as they are"
}
# system-wake-all - the Brobots out of robots-all-sleep's sleep (Vector's own wake); a Cozmo wakes on its next move
system-wake-all() {
  _gopod_sleep_timer_off
  echo "Brobots: waking up"
  _gopod_sleep_tool wake | sed 's/^ROBOT_SLEEP_DIRECT /  /'
}
# robots-all capture | release - every robot on the persona cards (its "robot: Vector 1" line), each by its body
# type's profile, _robot_profile_<body> <capture|release> <N>; robots-vectors, robots-cozmos, robots-scouts - one
# type's. A new robot is in by its card; a new kind of robot needs its profile here (and gets its robots-<kind>s).
_robots() {  # <body|all> <capture|release>
  local only="$1" act="${2/back/capture}" body n
  case "$act" in capture|release) ;; *) echo "robots-${only}${only:+s} capture | release" | sed 's/robots-alls/robots-all/'; return 1 ;; esac
  while read -r body n; do
    [ "$only" = all ] || [ "${body,,}" = "$only" ] || continue
    if declare -F "_robot_profile_${body,,}" >/dev/null; then "_robot_profile_${body,,}" "$act" "$n"
    else echo "$body $n: no profile for a $body yet - left"; fi
  done < <(cd "$GOPOD_ROOT/goverlord/runtime/songs/tools" && python3 -c '
import robot_commands_001 as rc
for b in rc.robots(): print(b["body"], b["robot"].split()[-1])')
}
robots-all() { _robots all "$@"; }
_robot_profile_cozmo() { _cozmo_step "$2" "$1"; }   # let go for the phone's Cozmo app, or taken back
_robot_profile_scout() { _scout_step "$2" "$1"; }   # let go for its phone mode, or taken back
_robot_profile_vector() {  # capture: GOPOD's wake, holding him; release: let go - his own self, the Vector app free
  local serial web="$GOPOD_WIREPOD_BASE_URL/api-sdk"
  serial="$(_gopod_robot_serial "ESN0$2")"
  [ -n "$serial" ] || { echo "Brobot $2: no serial in ~/.gopod_esns.json"; return 1; }
  if [ "$1" = release ]; then
    curl -s -m 10 -X POST "$web/release_behavior_control?serial=$serial" >/dev/null && echo "Brobot $2: released - his own self, the Vector app free" || { echo "Brobot $2: Wire-Pod not reached"; return 1; }
    return
  fi
  curl -s -m 10 -X POST "$web/conn_test?serial=$serial" >/dev/null
  curl -s -m 10 -X POST "$web/assume_behavior_control?serial=$serial&priority=high" >/dev/null
  curl -s -m 10 -X POST "$web/release_behavior_control?serial=$serial" >/dev/null
  sleep "$_BROBOTS_WHEEL_WAKE_RELEASE_SETTLE_SECONDS"
  curl -s -m 10 -X POST "$web/assume_behavior_control?serial=$serial&priority=high" >/dev/null && echo "Brobot $2: captured - GOPOD holds him" || { echo "Brobot $2: Wire-Pod not reached"; return 1; }
}
for _kind in $(declare -F | sed -n 's/^declare -f _robot_profile_//p'); do  # robots-vectors, robots-cozmos, robots-scouts
  eval "robots-${_kind}s() { _robots $_kind \"\$@\"; }"
done
unset _kind

vcube1() { _vcube 1 "$@"; }
vcube2() { _vcube 2 "$@"; }
vcubes() { vcube1 "$@"; vcube2 "$@"; }   # one after the other
allcubes() {  # allcubes off - every cube off: the Cozmos' cubes, then the one Vector cube (Brobot 1's)
  [ "$1" = off ] || { echo "allcubes off"; return 1; }
  cubes off; vcube1 off
}

# cubes - the Cozmo cubes' lights: off | food (solid blue) | red green blue white yellow purple cyan pink | blink [colour] | spin [colour] - add 1 or 2 for one Cozmo's cubes, else both
cubes() {
  local which="1 2" p=() n h out i keep="python3 .gopod_cozmo/cozmo_keep.py"
  for w in "$@"; do case "$w" in 1|2) which="$w" ;; *) p+=("$w") ;; esac; done
  [ ${#p[@]} -eq 0 ] && { echo "cubes off | food | red | green | blue | white | yellow | purple | cyan | pink | blink [colour] | spin [colour] - add 1 or 2 for one Cozmo"; return 1; }
  for n in $which; do
    h="$(_cozmo_host "$n")"
    _cozmo_put "$h" 2>/dev/null && _cozmo_fresh "$h" || { echo "Cozmo $n: its bridge isn't reached"; continue; }
    for i in 1 2 3 4 5 6 7 8; do [[ "$(ssh -n $_cozmo_ssh_opts "$h" "$keep status" 2>/dev/null)" == COZMO_UP* ]] && break; sleep 4; done
    out="$(ssh -n $_cozmo_ssh_opts "$h" "$keep cubes ${p[*]}" 2>&1)"
    case "$out" in
      *CUBES_OK*) echo "Cozmo $n: cubes ${p[*]}, ${out#*_OK }" ;;
      *NO_CUBES*) echo "Cozmo $n: no cubes found - tap or shake each cube to wake it, then again" ;;
      *NO_PATTERN*) echo "Cozmo $n: ${out#COZMO_NO_PATTERN }" ;;
      *) echo "Cozmo $n: cubes not done (${out:-no answer})" ;;
    esac
  done
}
# scout1-cam / scout2-cam - a Scout's camera, live, in a window (q closes it); nothing on the Scout moves
_scout_cam() {  # <address> <title>
  [ -n "$1" ] || { echo "no Scout address in the local config"; return 1; }
  python3 "$_GOPOD_SCOUT_TOOLS/scout_view.py" "$1" | ffplay -loglevel quiet -window_title "$2" -f mjpeg -vf scale=960:540 -
}
scout1-cam() { _scout_cam "$GOPOD_SCOUT_PNFH_HOST" "Scout 1 camera (Intel 404 PNFH)"; }
scout2-cam() { _scout_cam "$GOPOD_SCOUT_PNFT_HOST" "Scout 2 camera (Intel 404 PNFT)"; }
scout1() { _robot_run scout 1 "$@"; }          # INTEL 404 PNFH
scout2() { _robot_run scout 2 "$@"; }          # INTEL 404 PNFT
scouts() { scout1 "$@"; scout2 "$@"; }         # one after the other

# gonet - one map of every GOPOD device: its address, which Wi-Fi it's on, and whether it answers.
# Addresses come from the private local config, Wire-Pod's robot list and ~/.ssh/config - none written here.
_gonet_wifi() {  # NetworkManager's active Wi-Fi names (or "cable"), from the lines nmcli gives
  awk -F: '$2=="wifi" && $3=="connected" {w = w (w ? ", " : "") $4} $2=="ethernet" && $3=="connected" {c=1}
           END {print (w ? w : (c ? "cable" : "-"))}'
}
_gonet_row() { printf '%-10s %-16s %-28s %s\n' "$1" "${2:--}" "${3:--}" "$4"; }
gonet() (  # in its own shell: the terminal shows no job lines for the checks running side by side
  d="$(mktemp -d)"
  ( ip=$(hostname -I | awk '{print $1}'); w=$(nmcli -t -f DEVICE,TYPE,STATE,CONNECTION dev 2>/dev/null | _gonet_wifi)
    _gonet_row "Jetson" "$ip" "$w" "online (this box)" > "$d/1" ) &
  ( out=$(timeout 15 ssh -n -o BatchMode=yes -o ConnectTimeout=6 gopod-laptop 'hostname -I | cut -d" " -f1; nmcli -t -f DEVICE,TYPE,STATE,CONNECTION dev' 2>/dev/null)
    if [ -n "$out" ]; then _gonet_row "Laptop" "$(echo "$out" | head -1)" "$(echo "$out" | tail -n +2 | _gonet_wifi)" "online"
    else _gonet_row "Laptop" "" "" "no answer"; fi > "$d/2" ) &
  for n in 1 2; do
    ( ip=$(_gopod_robot_ip "$n"); ip="${ip%%:*}"
      w=$([ -n "$ip" ] && _gopod_robot_ssh "$ip" 'connmanctl services' 2>/dev/null | awk '/^\*A/ {print $2; exit}')
      if [ -n "$w" ]; then s=online; elif [ -n "$ip" ] && timeout 3 bash -c "</dev/tcp/$ip/443" 2>/dev/null; then s="online (no login)"; else s="no answer"; fi
      _gonet_row "Brobot $n" "$ip" "$w" "$s" > "$d/3$n" ) &
    ( h=$(_cozmo_host "$n")
      out=$(timeout 20 ssh -n $_cozmo_ssh_opts "$h" 'ip -4 route get 1.1.1.1 | grep -o "src [0-9.]*" | cut -d" " -f2; nmcli -t -f DEVICE,TYPE,STATE,CONNECTION dev' 2>/dev/null)  # its home address, not its Cozmo side
      if [ -n "$out" ]; then
        _gonet_row "T95-$n" "$(echo "$out" | head -1)" "$(echo "$out" | tail -n +2 | grep -v -i ':cozmo' | _gonet_wifi)" "online"
        c=$(echo "$out" | awk -F: 'tolower($4) ~ /^cozmo/ && $3=="connected" {print $4; exit}')
        _gonet_row "Cozmo $n" "" "${c:-not joined}" "$([ -n "$c" ] && echo "joined to T95-$n" || echo "no answer")"
      else _gonet_row "T95-$n" "" "" "no answer"; _gonet_row "Cozmo $n" "" "" "its T95 doesn't answer"; fi > "$d/4$n" ) &
  done
  s1="$GOPOD_SCOUT_PNFH_HOST" s2="$GOPOD_SCOUT_PNFT_HOST"
  for n in 1 2; do
    ( eval "ip=\$s$n"
      if [ -n "$ip" ] && timeout 3 bash -c "</dev/tcp/$ip/11311" 2>/dev/null; then s=online; else s="no answer"; fi
      _gonet_row "Scout $n" "$ip" "home Wi-Fi" "$s" > "$d/5$n" ) &
  done
  wait
  _gonet_row "DEVICE" "ADDRESS" "WI-FI" "ANSWERS"
  cat "$d"/1 "$d"/2 "$d"/31 "$d"/32 "$d"/41 "$d"/42 "$d"/51 "$d"/52 2>/dev/null
  rm -rf "$d"
)
# The T95 bridge boxes, one per Cozmo: t95find finds them on the network; t95make copies the T95 card in the
# Jetson's reader to an image (only reads it); t95write puts the newest image on the one card in the reader (erases it).
t95find() { bash "$HOME/.gopod_alias_lib/t95/t95_find.sh"; }
t95make() { sudo bash "$HOME/.gopod_alias_lib/t95/t95_image.sh" make; }
t95write() { sudo bash "$HOME/.gopod_alias_lib/t95/t95_image.sh" write "$@"; }
# robots - who has which robot today; robots "arm lift" - who would do it; robots "arm lift" --live - do it
robots() { python3 "$GOPOD_ROOT/goverlord/runtime/songs/tools/robot_commands_001.py" "$@"; }

# Without Claude: gotodo shows the list; gofinish puts the waiting update on this Jetson ("gofinish check" only looks).
gotodo() { cat "$(ls "$HOME"/crushn8r_git/gopod_notes/SUBPROJECTS_*.md | sort | tail -1)"; }  # the one list: the newest sub-projects file
gofinish() {
  bash "$HOME/.gopod_alias_lib/gofinish.sh" "$@"
  case $? in 10) goinit ;; 0) ;; *) return 1 ;; esac
}

# golaptop: the laptop's Beyond Linux copy, level with GitHub - the latest GOPOD (its own paths put
# back), its Docker core rebuilt (left stopped: one Wire-Pod per network), its tests run (~10 min).
golaptop() {
  echo "Laptop: getting the latest GOPOD..."
  ssh gopod-laptop 'cd ~/GOPOD && git checkout -q -- . && git pull -q --ff-only && bash goverlord/gopod_paths.sh --apply >/dev/null && git log -1 --format="Laptop: GOPOD at %h, %ad" --date=short' || { echo "Laptop: not updated."; return 1; }
  echo "Laptop: building its Docker core..."
  ssh gopod-laptop 'cd ~/GOPOD && bash goverlord/wire_pod_overlay/docker/build_core.sh > ~/gopod_dl/build_core.log 2>&1 && echo "Laptop: Docker core built (left stopped)." || { echo "Laptop: Docker core not built - see ~/gopod_dl/build_core.log there."; exit 1; }' || return 1
  echo "Laptop: running the tests, about 10 minutes. Leave this open."
  ssh gopod-laptop 'bash ~/gopod_dl/runtests.sh; if [ "$(cat ~/gopod_dl/tests.exit)" = 0 ]; then echo "Laptop: the tests passed."; else echo "Laptop: a test failed:"; grep "\"Action\":\"fail\"" ~/gopod_dl/tests.json | grep -o "\"Test\":\"[^\"]*\"" | cut -d\" -f4 | sort -u | head; exit 1; fi'
}
