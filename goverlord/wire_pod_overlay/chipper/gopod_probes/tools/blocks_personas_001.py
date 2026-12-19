#!/usr/bin/env python3
"""GOPOD's persona cards as the blocks page's personas (webroot/gopod_blocks), printed as its personas.js,
with the Cozmos' looks.
Wire-Pod runs this each time the page opens (gopod_blocks.go)."""
import json
import re
import subprocess
import sys
from pathlib import Path

CHIPPER = Path(__file__).resolve().parents[2]
CARDS = CHIPPER / "gopod_probes/topic_clusters/personas"
SETTINGS = json.loads((CHIPPER / "webroot/gopod_settings/05_voices_and_robots.json").read_text())
NOT_PRODUCTS = {"behaviours", "humans"}
TO_COME = "(to come)"
# What a body can do in a song; no body: the voice, from the chat page.
BODIES = {
    "Vector": ["wake", "arm lift", "nod", "say"],
    "Cozmo": ["wake", "arm lift", "nod", "look", "say"],
    "Scout": ["say"],
    "voice only": ["say"],
}


def persona(card):
    text = card.read_text(encoding="utf-8")
    head = dict(re.findall(r"^- \**([a-z ]+):\**\s*(.+)$", text.split("\n---", 1)[0], re.M))
    name = re.search(r"^# (.+)$", text, re.M).group(1).strip()
    head = {k: v.strip().replace("{name}", name) for k, v in head.items()}
    key = re.search(r"managers\.personas\.([A-Z0-9 ]+)\)", text)
    # the name the settings know this persona by: its settings heading, else its name or nickname
    voices = SETTINGS["reporter_voices"]["hosts"]
    call = next((k for k in (key and key.group(1), name, head.get("nickname")) if k in voices), key.group(1) if key else name)
    other = re.search(r"^\d+\. voice_of: (.+)$", text, re.M)  # speaks with another's voice (KEYS: Goverlord's)
    voice = voices.get(other.group(1).strip().upper() if other else call, TO_COME)
    crew = card.parent.name
    body = ("Vector" if crew in ("brobots", "hosts") else "Cozmo" if call in SETTINGS["cozmos"]["hosts"]
            else "Scout" if call in SETTINGS["scouts"]["hosts"] else "voice only")
    job = CHIPPER / f"gopod_probes/topic_clusters/company/ops_manual/jobs/job_descriptions/{card.stem}-job.md"
    tags = [crew.replace("_", " "), body, head.get("job", "")] + [w for w in re.split(r" or |, ", head.get("people call me", "")) if w]
    return {
        "id": card.stem, "name": name, "call": call, "nickname": head.get("nickname", TO_COME), "job": head.get("job", TO_COME),
        "crew": crew.replace("_", " "), "summary": head.get("summary", TO_COME), "body": body,
        "voice": "Vector's own" if body == "Vector" else voice, "can": BODIES[body],
        "tags": list(dict.fromkeys(t for t in tags if t)), "sessions": [],
        "card": str(card.relative_to(CHIPPER)), "job_card": job.is_file(),
    }


people = [persona(c) for c in sorted(CARDS.glob("*/*.md")) if c.parent.name not in NOT_PRODUCTS and c.name != "README.md"]
looks = subprocess.run([sys.executable, str(CHIPPER / SETTINGS["cozmos"]["tool"]), "looks"], capture_output=True, text=True, check=True).stdout.split()
print("const LOOKS = " + json.dumps(looks) + ";")
print("const PERSONAS = " + json.dumps(people, indent=1, ensure_ascii=False) + ";")
