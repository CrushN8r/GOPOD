#!/usr/bin/env python3
"""The repo as blocks, read live for the blocks page (webroot/gopod_blocks) - whatever is in the repo now, nothing typed in.
  blocks_repo_001.py                 the page's repo.js: every song on the shelf with its steps and words, and every
                                     folder - Wire-Pod runs this each time the page opens (gopod_blocks.go)
  blocks_repo_001.py folder <path>   one folder: its folders, its cards (head, sections, lines) and its other files"""
import json
import re
import subprocess
import sys
from pathlib import Path

REPO = Path(__file__).resolve().parents[5]
SONG_TOOLS = Path(__file__).resolve().parents[4] / "runtime/songs/tools"
sys.path.insert(0, str(SONG_TOOLS))
from run_robot_control_song_001 import parse_control_story_list  # noqa: E402 - the song engine's own reading of a story
from song_folders_001 import all_songs  # noqa: E402


def shelf():
    """Every song, in shelf order: its knobs, and each step with its words from the story (as load_golden_song joins them)."""
    songs = []
    for song_id, folder in all_songs().items():
        knobs = json.loads((folder / "knobs.json").read_text(encoding="utf-8"))
        words = {}
        story = (folder / "story.md").read_text(encoding="utf-8")
        for step_id, content in parse_control_story_list(story):
            words.setdefault(step_id, []).append(content["text"])
        taken, steps = {}, []
        for step in knobs.pop("steps", []):
            n = taken.get(step.get("step_id"), 0)
            taken[step.get("step_id")] = n + 1
            said = words.get(step.get("step_id"), [""])
            steps.append({"step": step, "text": said[min(n, len(said) - 1)]})
        title = re.search(r"^# (.+)$", story, re.M)
        songs.append({"id": song_id, "folder": folder.name, "title": title.group(1).strip() if title else song_id, "knobs": knobs, "steps": steps})
    return songs


def tracked():
    """Every file in the repo, as git has it (a private file isn't in git, so it isn't here)."""
    out = subprocess.run(["git", "-C", str(REPO), "ls-files", "-z"], capture_output=True, text=True, check=True).stdout
    return [Path(p) for p in out.split("\0") if p]


def folders(files):
    return sorted({str(up) for f in files for up in f.parents})


def card(path):
    """A card: its title, its head lines, and its sections with their lines."""
    out = {"file": path.name, "title": path.stem, "head": [], "sections": []}
    into, code = out["head"], False
    for line in path.read_text(encoding="utf-8", errors="replace").splitlines():
        text = line.strip()
        code = code != text.startswith("```")
        if not code and line.startswith("# ") and out["title"] == path.stem:
            out["title"] = line[2:].strip()
        elif not code and line.startswith("## "):
            into = []
            out["sections"].append({"name": line[3:].strip(), "lines": into})
        elif text and text != "---" and not text.startswith("```"):
            into.append(re.sub(r"^[-*] |\*\*", "", text))
    return out


def folder(path):
    files = tracked()
    if path not in folders(files):
        sys.exit(f"no folder {path!r} in the repo")
    here = [f for f in files if str(f.parent) == path and (REPO / f).is_file()]
    inside = sorted(p for p in folders(files) if p != path and str(Path(p).parent) == path)
    about = []
    for p in inside:
        readme = REPO / p / "README.md"
        text = readme.read_text(encoding="utf-8") if readme.is_file() else ""
        found = re.search(r"^- \**summary:\**\s*(.+)$", text, re.M)
        about.append({"path": p, "name": Path(p).name, "summary": found.group(1).strip() if found else ""})
    return {"path": path, "folders": about, "cards": [card(REPO / f) for f in here if f.suffix == ".md"],
            "files": [f.name for f in here if f.suffix != ".md"]}


if __name__ == "__main__":
    if sys.argv[1:2] == ["folder"]:
        print(json.dumps(folder(sys.argv[2]), ensure_ascii=False))
    else:
        print("const SHELF = " + json.dumps(shelf(), ensure_ascii=False) + ";")
        print("const FOLDERS = " + json.dumps(folders(tracked()), ensure_ascii=False) + ";")
