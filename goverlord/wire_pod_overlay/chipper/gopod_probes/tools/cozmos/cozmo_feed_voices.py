#!/usr/bin/env python3
"""The hungry Cozmos' words, each in its intern's own Cozmo voice: Cozmo 1 is GIT REPO's, Cozmo 2 is
CACHE PYC's. The words: global_knobs.json moves.explore.say. The voice: the intern's persona voice and
pitch (reporter_voices) with the Cozmo effects of the voice soft-lock (its pitch lift, speed and effects).
Writes ~/.gopod_alias_lib/cozmos/feed/<cozmo>_<word>.wav (22,050 Hz mono), which cozmo1 feed / cozmos feed
copy to each bridge (voice/feed_<word>.wav) for the feeding to say.

    python3 cozmo_feed_voices.py"""
import glob
import json
import os
import subprocess
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
CHIPPER = os.path.normpath(os.path.join(HERE, "..", "..", ".."))
KNOBS = os.path.normpath(os.path.join(CHIPPER, "..", "..", "runtime", "songs", "global_knobs.json"))
OUT = os.path.expanduser("~/.gopod_alias_lib/cozmos/feed")
INTERNS = {"cozmo1": "GIT REPO", "cozmo2": "CACHE PYC"}  # each Cozmo's intern
CHAIN = "speed 1.07 pitch -117 tempo 0.935 chorus 0.8 0.9 22 0.55 0.4 5 -s contrast 30 lowpass 5800 highpass 180"
LIFT, SPEED = 420, 0.97  # the soft-lock's pitch lift (cents) and speed


def main():
    rv = {k: v for f in sorted(glob.glob(os.path.join(CHIPPER, "webroot", "gopod_settings", "[0-9]*.json")))
          for k, v in json.load(open(f)).items()}["reporter_voices"]
    words = json.load(open(KNOBS))["moves"]["explore"]["say"]
    os.makedirs(OUT, exist_ok=True)
    jobs, made = [], []
    for cozmo, who in INTERNS.items():
        for word, text in words.items():
            raw = os.path.join(OUT, "%s_%s_raw.wav" % (cozmo, word))
            jobs.append({"voice": rv["hosts"][who], "text": text, "out": raw, "speed": SPEED,
                         "pitch_cents": rv["voice_tweaks"][who]["pitch_cents"] + LIFT, "fx_chain": CHAIN, "fx_wet": 1.0})
            made.append((raw, os.path.join(OUT, "%s_%s.wav" % (cozmo, word))))
    env = dict(os.environ, HF_HOME=rv["hf_home"])
    p = subprocess.run([rv["python"], os.path.join(CHIPPER, rv["worker"])], input="\n".join(json.dumps(j) for j in jobs) + "\n",
                       capture_output=True, text=True, env=env, cwd=CHIPPER, timeout=600)
    ok = True
    for raw, wav in made:
        if not os.path.exists(raw):
            print("COZMO_FEED_VOICES_MISSING", os.path.basename(wav), p.stderr[-300:])
            ok = False
            continue
        subprocess.run(["ffmpeg", "-loglevel", "error", "-y", "-i", raw, "-ar", "22050", "-ac", "1", "-sample_fmt", "s16", wav],
                       check=True)
        os.remove(raw)
        if os.path.exists(raw.replace(".wav", ".words.json")):
            os.remove(raw.replace(".wav", ".words.json"))
    print("COZMO_FEED_VOICES_OK" if ok else "COZMO_FEED_VOICES_PART", len(made), "sounds in", OUT)
    return 0 if ok else 1


if __name__ == "__main__":
    sys.exit(main())
