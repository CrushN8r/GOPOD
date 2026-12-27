#!/usr/bin/env python3
"""GOPOD's persona cards, read once for everyone: the robots' command pipeline (robot_commands_001.py), the blocks
page and the shop.
  blocks_personas_001.py              the blocks page's personas.js (webroot/gopod_blocks), with the robots and the
                                      Cozmos' looks - Wire-Pod runs this each time the page opens (gopod_blocks.go)
  blocks_personas_001.py shop <file>  the shop's sheet: a WooCommerce import, every row unpublished and hidden"""
import csv
import json
import re
import subprocess
import sys
from pathlib import Path

CHIPPER = Path(__file__).resolve().parents[2]
CARDS = CHIPPER / "gopod_probes/topic_clusters/personas"
SETTINGS = {k: v for f in sorted((CHIPPER / "webroot/gopod_settings").glob("[0-9]*.json")) for k, v in json.loads(f.read_text()).items()}
NOT_PRODUCTS = {"behaviours", "humans"}
TO_COME = "(to come)"


def name_of(card):
    """a persona's name is its card's file name, title-cased, with the spellings list's
    words as written (persona_profiles.spellings on brobot-answers.md)"""
    answers = (CHIPPER / "gopod_probes/topic_clusters/company/ops_manual/answers/brobot-answers.md").read_text(encoding="utf-8")
    m = re.search(r"^\d+\. spellings: (.+)$", answers, re.M)
    name = " " + " ".join(w.capitalize() for w in re.split(r"[-_ ]", card.stem)) + " "
    for sp in (m.group(1).split("|") if m else []):
        key = " ".join(re.split(r"[- ]", sp.strip()))
        name = re.sub(r"(?i) " + re.escape(key) + " ", " " + sp.strip() + " ", name)
    return name.strip()


def persona(card):
    text = card.read_text(encoding="utf-8")
    head = dict(re.findall(r"^- \**([a-z ]+):\**\s*(.+)$", text.split("\n---", 1)[0], re.M))
    name = name_of(card)
    head = {k: v.strip().replace("{name}", name) for k, v in head.items()}
    key = re.search(r"managers\.personas\.([A-Z0-9 ]+)\)", text)
    # the name the settings know this persona by: its settings heading, else its name or nickname
    voices = SETTINGS["reporter_voices"]["hosts"]
    call = next((v for k in (key and key.group(1), name, head.get("nickname")) if k for v in voices if v.upper() == k.upper()), key.group(1) if key else name)
    other = re.search(r"^\d+\. voice_of: (.+)$", text, re.M)  # speaks with another's voice (KEYS: Goverlord's)
    voice = voices.get(other.group(1).strip().upper() if other else call, TO_COME)
    crew = card.parent.name
    robot = head.get("robot", TO_COME)  # the robot it has today ("Cozmo 1"); its body is the kind
    body = robot if robot.startswith(("none", "(")) else robot.split()[0]
    job = CHIPPER / f"gopod_probes/topic_clusters/company/ops_manual/jobs/job_descriptions/{card.stem}-job.md"
    tags = [crew.replace("_", " "), body, head.get("job", "")] + [w for w in re.split(r" or |, ", head.get("people call me", "")) if w]
    return {
        "id": card.stem, "name": name, "call": call, "nickname": head.get("nickname", TO_COME), "job": head.get("job", TO_COME),
        "crew": crew.replace("_", " "), "summary": head.get("summary", TO_COME), "robot": robot, "body": body,
        "voice": "Vector's own" if body == "Vector" else voice, "can": head.get("can do", TO_COME).split(", "),
        "tags": list(dict.fromkeys(t for t in tags if t)), "sessions": [],
        "card": str(card.relative_to(CHIPPER)), "job_card": job.is_file(),
    }


def people():
    return [persona(c) for c in sorted(CARDS.glob("*/*.md")) if c.parent.name not in NOT_PRODUCTS and c.name != "README.md"]


def robots(everyone=None):
    """Every robot, in order: its key in a song, its name, who has it today, its body, and what it can do - from that card."""
    cards = everyone or people()
    out = []
    for robot in ["Vector 1", "Vector 2", *SETTINGS["cozmos"]["hosts"], *SETTINGS["scouts"]["hosts"]]:
        body, n = robot.split()
        wearer = next((p for p in cards if p["robot"] == robot), None)
        kind = wearer or next((p for p in cards if p["body"] == body), None)  # nobody has it today: what its kind can do
        name = f"Brobot {n}" if body == "Vector" else robot
        out.append({"key": name.lower().replace(" ", "_"), "name": name, "robot": robot, "who": wearer["name"] if wearer else "", "body": body,
                    "can": kind["can"] if kind else []})
    return out


def shop(path, everyone):
    with open(path, "w", newline="", encoding="utf-8") as f:
        out = csv.writer(f)
        out.writerow(["Type", "SKU", "Name", "Published", "Visibility in catalog", "Short description", "Description", "Categories", "Tags",
                      "Meta: gopod_object_id", "Meta: gopod_object_type", "Meta: gopod_source_path"])
        for p in everyone:
            about = f"Nickname: {p['nickname']}. Job: {p['job']}. Body: {p['body']}. Can: {', '.join(p['can'])}. Sessions: {', '.join(p['sessions']) or TO_COME}."
            out.writerow(["simple", "gopod-persona-" + p["id"], p["name"], 0, "hidden", p["summary"], about,
                          f"GOPOD Personas > {p['crew'].capitalize()}", ", ".join(t.replace(",", "") for t in p["tags"]),
                          p["id"], "persona", p["card"]])


if __name__ == "__main__":
    everyone = people()
    if sys.argv[1:2] == ["shop"]:
        shop(sys.argv[2], everyone)
    else:
        looks = subprocess.run([sys.executable, str(CHIPPER / SETTINGS["cozmos"]["tool"]), "looks"], capture_output=True, text=True, check=True).stdout.split()
        print("const LOOKS = " + json.dumps(looks) + ";")
        tokens = json.loads((CHIPPER / "animation_vocab.json").read_text())["tokens"]
        print("const ANIMATIONS = " + json.dumps([t["name"] for t in tokens if not t["name"].endswith("Getout")]) + ";")
        print("const ROBOTS = " + json.dumps(robots(everyone)) + ";")
        print("const PERSONAS = " + json.dumps(everyone, indent=1, ensure_ascii=False) + ";")
