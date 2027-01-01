#!/usr/bin/env python3
"""Robot-picker v1 - reassigns a single step's `speaker` field between brobot_1/brobot_2, writing through the same proven load/mutate/write path phcal_apply_001.py uses: the shared knobs_envelope_001.load_knobs_envelope() resolver (dirty zKnobs.json-over-clean knobs.json, whole-file read), then a whole-file json.dump(indent=2) back."""
import os
import json
import sys
from pathlib import Path

GOPOD = os.path.expanduser(os.getenv("GOPOD_REPO_ROOT", "~/crushn8r_git/GOPOD"))
sys.path.insert(0, GOPOD + "/goverlord/runtime/songs/tools")
from knobs_envelope_001 import load_knobs_envelope, save_knobs_envelope

VALID_SPEAKERS = ("brobot_1", "brobot_2")


def main():
    if len(sys.argv) < 3:
        print("ROBOT_PICK_USAGE robot_pick_001.py <step_id> <brobot_1|brobot_2> [--yes] [--knobs <path>]")
        return 1
    step_id = sys.argv[1]
    new_speaker = sys.argv[2]
    if new_speaker not in VALID_SPEAKERS:
        print(f"ROBOT_PICK_BLOCKED speaker {new_speaker!r} not one of {VALID_SPEAKERS}")
        return 1
    apply = "--yes" in sys.argv
    if "--knobs" not in sys.argv:
        print("ROBOT_PICK_USAGE --knobs <path to song's knobs.json> is required")
        return 1
    knobs_path = Path(sys.argv[sys.argv.index("--knobs") + 1])

    KNOBS_PATH, envelope = load_knobs_envelope(knobs_path.parent)

    step = next((s for s in envelope.get("steps", []) if s.get("step_id") == step_id), None)
    if step is None:
        print(f"ROBOT_PICK_BLOCKED step_id {step_id!r} not found in {KNOBS_PATH}")
        return 1
    if "speaker" not in step:
        print(f"ROBOT_PICK_BLOCKED step_id {step_id!r} has no speaker field - not a plain-data-speaker step")
        return 1

    old_speaker = step["speaker"]
    print(f"ROBOT_PICK diff for step_id={step_id!r}:")
    flag = "" if old_speaker == new_speaker else "  <-- CHANGES"
    print(f"  speaker: {old_speaker} -> {new_speaker}{flag}")

    if not apply:
        print("\nROBOT_PICK_DRY re-run with --yes to write the above into knobs.json")
        return 0

    step["speaker"] = new_speaker
    save_knobs_envelope(KNOBS_PATH, envelope)  # knobs.json, and zKnobs.md when the song has one
    print(f"\nROBOT_PICK_WRITTEN step_id={step_id!r} updated in {KNOBS_PATH}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
