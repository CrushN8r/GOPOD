#!/usr/bin/env python3
"""The one command pipeline: a command goes to every robot (or the one named). A robot whose card has it does
it; no match - next robot. A robot that has it but doesn't answer is reported, never taken for "no match".
A new robot or move: its persona card's "can do:", and how its body does it, in HOW.

  robot_commands_001.py                          every robot and what it can do
  robot_commands_001.py arm lift                 who would do it (nothing moves)
  robot_commands_001.py --live swivel degrees=45 does it
  robot_commands_001.py --live --who scout_1 night vision setting=auto
  robot_commands_001.py --live --who cozmo_1 animation animation_token=dizzy"""
import functools
import importlib.util
import json
import math
import os
import re
import shlex
import subprocess
import sys
import tempfile
import threading
import time
from pathlib import Path

from knobs_envelope_001 import load_global_knobs

CHIPPER = Path(__file__).resolve().parents[4] / "goverlord/wire_pod_overlay/chipper"
CARDS_TOOL = CHIPPER / "gopod_probes/tools/blocks_personas_001.py"
SCOUT_TOOL = CHIPPER / "gopod_probes/tools/scouts/scout_move.py"
SENSE_TOOL = CHIPPER / "gopod_probes/tools/scouts/scout_sense.py"
ALL = "all_robots"
# a song step's note -> the command, as the cards say it
NOTES = {"animation": "animation", "arm_cue": "arm lift", "nod": "nod", "look": "look", "swivel": "swivel", "sideways": "sideways", "night_vision": "night vision", "explore": "explore", "forward": "forward", "stop": "stop", "distance": "distance", "sees": "sees"}


@functools.lru_cache(maxsize=1)
def _cards():
    spec = importlib.util.spec_from_file_location("gopod_persona_cards", CARDS_TOOL)
    mod = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(mod)
    return mod.robots(), mod.SETTINGS


def robots():
    return _cards()[0]


def robot(key):
    return next((r for r in robots() if r["key"] == key), None)


def settings():
    return _cards()[1]


def address(bot):
    """a Cozmo's bridge (the machine on its Wi-Fi) or a Scout - from local_config, never the repo."""
    part = settings()[bot["body"].lower() + "s"]
    try:
        text = Path(os.path.expanduser(part["local_config"])).read_text()
    except OSError:
        return ""
    vals = dict(re.findall(r'^\s*(?:export\s+)?([A-Za-z_]\w*)=["\']?([^"\'\s#]+)', text, re.M))
    return vals.get(part["hosts"][bot["robot"]], "")


def cozmo_ssh(bridge):
    """ssh to a Cozmo's bridge over one shared connection: the first call opens it, every move after
    reuses it - a new login costs a slow bridge over a second, longer than a wave's beat."""
    path = os.path.join(tempfile.gettempdir(), "gopod_cozmo_ssh_%C")
    return ["ssh", "-o", "BatchMode=yes", "-o", "ConnectTimeout=6", "-o", "StrictHostKeyChecking=no",
            "-o", "UserKnownHostsFile=/dev/null", "-o", "LogLevel=ERROR", "-o", "ControlMaster=auto",
            "-o", f"ControlPath={path}", "-o", "ControlPersist=600", bridge]


def _run(cmd, sound=None):
    try:
        out = subprocess.run(cmd, input=sound, capture_output=True, timeout=60)
    except subprocess.TimeoutExpired:
        return {"ok": False, "error": "no answer"}
    text = (out.stdout + out.stderr).decode(errors="replace").strip()
    if out.returncode == 0 and "_OK" in text:
        return {"ok": True, "output": text[-200:]}
    return {"ok": False, "error": text.splitlines()[-1][-200:] if text else "no answer"}


def _cozmo(bot, *words, sound=None):
    """one helper command on a Cozmo's bridge; sound: a sound's bytes on its stdin (the command's last word -)."""
    cz, bridge = settings()["cozmos"], address(bot)
    if not bridge:
        return {"ok": False, "error": "no bridge in local_config"}
    tool = os.path.join(cz["remote_dir"], os.path.basename(cz["tool"]))
    return _run(cozmo_ssh(bridge) + [shlex.join(["python3", tool, *map(str, words)])], sound)


def cozmo_sound(path):
    """a sound made for a Cozmo: its own rate (cozmos.sound_rate), mono 16-bit, so its bridge plays it at once."""
    return subprocess.run(["sox", str(path), "-r", str(settings()["cozmos"]["sound_rate"]), "-c", "1", "-b", "16", "-t", "wav", "-"],
                          capture_output=True, timeout=60).stdout


@functools.lru_cache(maxsize=1)
def _animations():
    """every animation by name, with its clip for each body (animation_vocab.json, GOPOD's one list)."""
    return {t["name"]: t for t in json.loads((CHIPPER / "animation_vocab.json").read_text())["tokens"]}


def cozmo_clip(token):
    """a Cozmo's own clip for an animation: its file and its name, then - when it has them - where it is cut and how
    long it lasts, in ms (cozmo_cut_ms, cozmo_length_ms), and the head angle its last head move ends on
    (cozmo_end_head_deg) - [] when Cozmos have none."""
    t = _animations().get(token, {})
    clip = t.get("cozmo_clip", "").split()
    if clip and "cozmo_cut_ms" in t and "cozmo_length_ms" in t:
        clip += [str(t["cozmo_cut_ms"]), str(t["cozmo_length_ms"])] + ([str(t["cozmo_end_head_deg"])] if "cozmo_end_head_deg" in t else [])
    return clip


def ready_animation(bot, token):
    """before a song: the clip is on the Cozmo's bridge and ready, so it plays on the beat. The files are the Cozmo app's
    own - kept on this machine (cozmos.anims), never in the repo."""
    clip, cz, bridge = cozmo_clip(token), settings()["cozmos"], address(bot)
    if not clip or not bridge:
        return None
    track = Path(os.path.expanduser(cz["anims"])) / f"{clip[1]}.wav"  # the clip's own sounds (cozmo_clip_sound.py)
    if track.is_file():
        there = shlex.quote(f"{cz['remote_dir']}/anims/{track.name}")
        subprocess.run(cozmo_ssh(bridge) + [f"mkdir -p {cz['remote_dir']}/anims; test -s {there} || cat > {there}"],
                       input=track.read_bytes(), capture_output=True, timeout=30)
    done = _cozmo(bot, "anim_ready", *clip)
    if "COZMO_NO_ANIM" in done.get("error", ""):
        try:
            data = (Path(os.path.expanduser(cz["anims"])) / f"{clip[0]}.bin").read_bytes()
        except OSError:
            return done
        there = f"{cz['remote_dir']}/anims"
        subprocess.run(cozmo_ssh(bridge) + [f"mkdir -p {there} && cat > {shlex.quote(f'{there}/{clip[0]}.bin')}"], input=data, capture_output=True, timeout=30)
        done = _cozmo(bot, "anim_ready", *clip)
    return done


def _scout(bot, *words):
    host = address(bot)
    return _run([sys.executable, str(SCOUT_TOOL), host, *map(str, words)]) if host else {"ok": False, "error": "no address in local_config"}


def _sense(bot, *words):
    """a Scout's wait on its senses: until met or the time is up - the song goes on either way."""
    host = address(bot)
    return _run([sys.executable, str(SENSE_TOOL), host, *map(str, words)]) if host else {"ok": False, "error": "no address in local_config"}


def _pace(command, bot):
    return settings()["robot_moves"][command][bot["body"]]


def turn(bot, degrees):
    """a tracked robot's swivel: its left track's mm/s (the right one's is its opposite) and how long; + degrees is left."""
    pace = _pace("swivel", bot)
    seconds = math.radians(abs(degrees)) * pace["turn_width_mm"] / 2 / pace["mm_s"]
    return (-pace["mm_s"] if degrees > 0 else pace["mm_s"]), round(seconds, 3)


def _vector_arm(bot, step, go):
    return go.control.run_arm_cue(go.mod, go.serial(bot), step["cycles"], step["hold_seconds"], True, speed=step["speed"], manage_control=go.manage_control)


def _vector_nod(bot, step, go):
    return go.control.run_nod(go.mod, go.serial(bot), step["hold_seconds"], True, speed=step["speed"], manage_control=go.manage_control)


def _vector_swivel(bot, step, go):
    left, seconds = turn(bot, step["degrees"])
    return go.control.run_move_reverse(go.mod, go.serial(bot), True, seconds, lw=left, rw=-left, manage_control=go.manage_control)


def _cozmo_arm(bot, step, go):
    for _ in range(step["cycles"]):
        done = _cozmo(bot, "arm1", step["speed"], step["hold_seconds"])
        if not done["ok"]:
            break
    return done


def _cozmo_animation(bot, step, go):  # plays fully; hold_seconds is the Vectors'
    """sound_path: a sound that starts with the clip, through the Cozmo's speaker (the step's with_sound)."""
    clip = cozmo_clip(step["animation_token"])
    if not clip:
        return {"ok": True, "no_match": True}
    if step.get("sound_path"):
        return _cozmo(bot, "anim", *clip, "-", sound=cozmo_sound(step["sound_path"]))
    return _cozmo(bot, "anim", *clip)


def _cozmo_feed_voice(bot):
    """its wearer's hungry words to its bridge (voice/feed_<word>.wav): the alias's _cozmo_feed_voice, the one way."""
    n, bridge = bot["key"].split("_")[-1], address(bot)
    if bridge:
        subprocess.run(["bash", "-c", 'source "$1" >/dev/null 2>&1; _cozmo_feed_voice "$2" "$3"', "_",
                        os.path.expanduser("~/.gopod_alias_lib/brobots.sh"), n, bridge], capture_output=True, timeout=600)


def _cozmo_explore(bot, step):
    """explore; a feed (the step's "feed"): hungry until it has eaten every cube; a meal (the step's "meal"): a
    meal's cubes (bites) - it waits till it's done."""
    if not step.get("feed") and not step.get("meal"):
        return _cozmo(bot, "explore", step["seconds"], step["meal_hours"], step["bites"])
    _cozmo_feed_voice(bot)
    cubes = step["bites"] if step.get("meal") else step["feed_cubes"]
    done = _cozmo(bot, "explore", step["feed_seconds"], step["meal_hours"], step["bites"], cubes)
    end = time.monotonic() + step["feed_seconds"] + 100  # its eating, then its drive home
    while done["ok"] and time.monotonic() < end:
        time.sleep(5)
        state = _cozmo(bot, "explore_status")
        if "done" in state.get("output", "") or not state["ok"]:
            return state
    return done


def _vector_animation(bot, step, go):
    import golden_song_runner_001 as golden
    return golden.run_animation_only(go.mod, go.serial(bot), step["animation_token"], step["hold_seconds"], True, manage_control=go.manage_control)


# How each body does each command.
HOW = {
    "animation": {"Vector": _vector_animation, "Cozmo": _cozmo_animation},
    "arm lift": {"Vector": _vector_arm, "Cozmo": _cozmo_arm},
    "nod": {"Vector": _vector_nod, "Cozmo": lambda bot, step, go: _cozmo(bot, "nod1", step["speed"], step["hold_seconds"])},
    "look": {"Cozmo": lambda bot, step, go: _cozmo(bot, "look", step["look"], step["seconds"])},
    "swivel": {"Vector": _vector_swivel, "Cozmo": lambda bot, step, go: _cozmo(bot, "swivel", *turn(bot, step["degrees"])),
               "Scout": lambda bot, step, go: _scout(bot, "swivel", step["degrees"], _pace("swivel", bot)["rad_s"])},
    "sideways": {"Scout": lambda bot, step, go: _scout(bot, "sideways", step["cm"], _pace("sideways", bot)["m_s"])},
    "forward": {"Scout": lambda bot, step, go: _scout(bot, "forward", step["cm"], _pace("forward", bot)["m_s"])},
    "stop": {"Scout": lambda bot, step, go: _scout(bot, "stop")},
    "night vision": {"Scout": lambda bot, step, go: _scout(bot, "night_vision", step["setting"])},
    "distance": {"Scout": lambda bot, step, go: _sense(bot, "distance", step["cm"], min(55, step["seconds"]))},
    "sees": {"Scout": lambda bot, step, go: _sense(bot, "sees", step["what"], min(55, step["seconds"]))},
    "explore": {"Cozmo": lambda bot, step, go: _cozmo_explore(bot, step)},
}


class Go:
    """What the Vectors' moves need: the song's robot calls, its moves, and who holds control."""

    def __init__(self, mod, control, manage_control=True):
        self.mod, self.control, self.manage_control = mod, control, manage_control

    def serial(self, bot):
        return self.mod.BROBOT_2_SERIAL if bot["key"] == "brobot_2" else self.mod.BROBOT_1_SERIAL


def run_command(note, who, step, go, live):
    """The command (a step's note) to every robot, or to one: all that can, at the same time."""
    command = NOTES[note]
    step = {**load_global_knobs()["moves"][note], **step}
    line = robots() if who == ALL else [r for r in robots() if r["key"] == who]
    if not line:
        return {"ok": False, "error": f"no such robot: {who}"}
    said, jobs = {}, []

    def do(bot):
        try:
            said[bot["key"]] = HOW[command][bot["body"]](bot, step, go)
        except Exception as exc:  # noqa: BLE001 - one robot never stops the rest
            said[bot["key"]] = {"ok": False, "error": repr(exc)}

    for bot in line:
        if command not in bot["can"]:
            said[bot["key"]] = {"ok": True, "no_match": True}
        elif not live:
            said[bot["key"]] = {"ok": True, "mode": "dry"}
        else:
            jobs.append(threading.Thread(target=do, args=(bot,), daemon=True))
            jobs[-1].start()
    for job in jobs:
        job.join()
    for bot in line:
        r = said[bot["key"]]
        state = "no match, next robot" if r.get("no_match") else "would do it" if r.get("mode") == "dry" else "done" if r["ok"] else "not done: " + str(r.get("error", "no answer"))
        print(f"ROBOT_COMMAND {command}: {bot['name']} - {state}", flush=True)
        if live and bot["body"] == "Cozmo" and command in bot["can"]:
            log_robot(go, bot["name"], command, step, r)
    return {"ok": all(r["ok"] for r in said.values()), "command": command, "robots": {k: said[k] for k in (b["key"] for b in line)}}


def log_robot(go, name, command, step, result):
    """a Cozmo's move into the session's chat log (chat.jsonl) and Wire-Pod's log, through Wire-Pod - no bubble."""
    what = " ".join(w for w in (command, step.get("animation_token") or "", "with " + step["with_sound"] if step.get("with_sound") else "") if w)
    told = ("done, " + re.sub(r"^COZMO_\w+_OK\s*", "", result.get("output") or "")).strip(", ") if result.get("ok") else "not done: " + str(result.get("error", "no answer"))
    try:
        go.mod.wirepod_web_send_form("/api-sdk/gopod_robot_log", {"who": name, "text": f"{what} - {told}"}, timeout=5)
    except Exception:  # noqa: BLE001 - the log never stops a move
        pass


def main(argv):
    live, who, words, step = False, ALL, [], {}
    argv = list(argv)
    while argv:
        a = argv.pop(0)
        if a == "--live":
            live = True
        elif a == "--who":
            who = argv.pop(0) if argv else ""
        elif "=" in a:
            k, v = a.split("=", 1)
            step[k] = float(v) if re.fullmatch(r"-?\d+(\.\d+)?", v) else v
        else:
            words.append(a.lower())
    if "cycles" in step:
        step["cycles"] = int(step["cycles"])
    note = next((n for n, c in NOTES.items() if c == " ".join(words)), "")
    if not note:
        for r in robots():
            print(f"{r['name']:9} {r['who'] or '(nobody today)':20} {', '.join(r['can'])}")
        print("commands: " + ", ".join(NOTES.values()))
        return 0 if not words else 1
    go = None
    if live:
        import golden_song_runner_001 as golden
        go = Go(golden._load_runner_module(), golden._load_control_song_module())
    return 0 if run_command(note, who, step, go, live)["ok"] else 1


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
