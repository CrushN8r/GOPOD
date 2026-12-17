"""Song dialogue normalizer - ONE shared reader returning any song's spoken dialogue in a single standard in-memory shape, for TOOLING to consume (the score printer, any future notation/player/editor)."""

import importlib.util
import re
from pathlib import Path

from knobs_envelope_001 import load_knobs_envelope

CONTROL_SONG_RUNNER_PATH = Path(__file__).resolve().parent / "run_robot_control_song_001.py"

GENERATION_MODE_AUTHORED = "authored"
GENERATION_MODE_HINT_GUIDED_LIVE = "hint-guided-live"
GENERATION_MODE_NOT_STORED = "not-stored"


def _load_control_mod():
    spec = importlib.util.spec_from_file_location("run_robot_control_song_001", str(CONTROL_SONG_RUNNER_PATH))
    mod = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(mod)
    return mod


def _row(step_id, speaker, section, kind, text, generation_mode, hint=None):
    return {
        "step_id": step_id,
        "speaker": speaker,
        "section": section,
        "kind": kind,
        "text": text,
        "generation_mode": generation_mode,
        "hint": hint,
    }


def _normalize_a_or_b(knobs, story):
    steps = knobs.get("steps", [])
    any_real_text = any(story.get(s.get("step_id", ""), {}).get("text", "") for s in steps)
    rows = []
    for s in steps:
        step_id = s.get("step_id", "")
        speaker = s.get("speaker") or "brobot_1"
        section = s.get("section")
        kind = s.get("note", "")
        if any_real_text:
            text = story.get(step_id, {"text": ""}).get("text", "")
            mode = GENERATION_MODE_AUTHORED
        else:
            text = ""
            mode = GENERATION_MODE_NOT_STORED
        rows.append(_row(step_id, speaker, section, kind, text, mode))
    return ("A" if any_real_text else "B"), rows


def normalize_song_dialogue(song_dir):
    """The one public entry point. Returns:
      {"song_id": str|None, "category": "A"|"B"|"E",
       "supported": bool, "reason": str|None, "rows": [dict, ...]}
    `rows` is empty and `supported` is False for Category E (or any song
    whose knobs.json shape isn't recognized) - never a crash, never a
    guessed/invented row."""
    song_dir = Path(song_dir)
    try:
        _knobs_path, knobs = load_knobs_envelope(song_dir)
    except Exception as exc:  # noqa: BLE001 - a missing/unparseable knobs.json is a real E case, not a bug to hide
        return {
            "song_id": None, "category": "E", "supported": False,
            "reason": f"no readable knobs.json/zKnobs.json at {song_dir} ({exc})",
            "rows": [],
        }

    song_id = knobs.get("song_id")
    steps = knobs.get("steps", [])
    if not song_id or not steps:
        return {
            "song_id": song_id, "category": "E", "supported": False,
            "reason": "no song_id/steps in knobs.json - not a note/movement/line-based song schema",
            "rows": [],
        }

    first = steps[0]
    story_path = song_dir / "story.md"
    story_text = story_path.read_text(encoding="utf-8") if story_path.exists() else ""

    if "note" in first:
        control_mod = _load_control_mod()
        story = control_mod.parse_control_story_md(story_text)
        category, rows = _normalize_a_or_b(knobs, story)
    else:
        return {
            "song_id": song_id, "category": "E", "supported": False,
            "reason": f"step shape not recognized (keys: {sorted(first.keys())})",
            "rows": [],
        }

    return {"song_id": song_id, "category": category, "supported": True, "reason": None, "rows": rows}
