#!/usr/bin/env python3
"""The repo as blocks, read live for the blocks page (webroot/gopod_blocks) - whatever is in the repo now, nothing typed in.
  blocks_repo_001.py                 the page's repo.js: every song on the shelf with its steps and words, and every
                                     folder - Wire-Pod runs this each time the page opens (gopod_blocks.go)
  blocks_repo_001.py folder <path>   one folder: its folders, its cards (head, sections, lines) and its other files
  blocks_repo_001.py song <id> | card <path> | setting <name>   one of them, to change on the page (saved by
                                     blocks_save_001.py)"""
import hashlib
import json
import re
import subprocess
import sys
from pathlib import Path

REPO = Path(__file__).resolve().parents[5]
SETTINGS = REPO / "goverlord/wire_pod_overlay/chipper/webroot/gopod_settings"
PEOPLE = REPO / "goverlord/wire_pod_overlay/chipper/gopod_probes/topic_clusters/personas"
SONG_TOOLS = Path(__file__).resolve().parents[4] / "runtime/songs/tools"
sys.path.insert(0, str(SONG_TOOLS))
from run_robot_control_song_001 import parse_control_story_list  # noqa: E402 - the song engine's own reading of a story
from song_folders_001 import all_songs  # noqa: E402


def stamp(*files):
    """What these files say right now: a save is refused when one has changed since the page read it."""
    return hashlib.md5(b"\0".join(f.read_bytes() for f in files)).hexdigest()


def song(song_id, folder):
    """A song: its knobs, and each step with its words from the story (as load_golden_song joins them)."""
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
    return {"id": song_id, "folder": folder.name, "title": title.group(1).strip() if title else song_id, "knobs": knobs, "steps": steps,
            "stamp": stamp(folder / "knobs.json", folder / "story.md")}


def shelf():
    """Every song, in shelf order."""
    return [song(song_id, folder) for song_id, folder in all_songs().items()]


def tracked():
    """Every file in the repo, as git has it (a private file isn't in git, so it isn't here)."""
    out = subprocess.run(["git", "-C", str(REPO), "ls-files", "-z"], capture_output=True, text=True, check=True).stdout
    return [Path(p) for p in out.split("\0") if p]


def folders(files):
    return sorted({str(up) for f in files for up in f.parents})


# a line of a card: what it starts with (a dash or a number, then a name in bold with a colon, or a head line's own), and its words
LINE = re.compile(r"^(\s*(?:[-*]\s+|\d+\.\s+)?(?:\*\*[^*]+(?::\*\*|\*\*:)\s*)?)(.*?)(\s*)$")
HEAD_LINE = re.compile(r"^(\s*(?:[-*]\s+)?(?:\*\*[^*]+(?::\*\*|\*\*:)\s*|[a-z][a-z ]{0,30}:\s+)?)(.*?)(\s*)$")


def card_rows(text):
    """A card's lines, each as it's written, with what it is: title, part, line - or kept (an empty line, a rule, a code block)."""
    rows, code, head = [], False, True
    for n, raw in enumerate(text.split("\n")):
        line = raw.strip()
        fence = line.startswith("```")
        code = code != fence
        if line == "---":
            head = False
        kind = "kept" if not line or line == "---" or fence or code else "title" if raw.startswith("# ") else "part" if raw.startswith("## ") else "line"
        if kind == "part":
            head = False
        pre, words, end = (HEAD_LINE if head else LINE).match(raw).groups() if kind == "line" else {"title": ("# ", raw[2:], ""), "part": ("## ", raw[3:], "")}.get(kind, ("", raw, ""))
        rows.append({"n": n, "kind": kind, "pre": pre, "text": words, "end": end})
    return rows


def card(path):
    """A card: its title, its head lines, and its sections with their lines."""
    out = {"path": str(path.relative_to(REPO)), "file": path.name, "title": path.stem, "head": [], "sections": [], "stamp": stamp(path)}
    into = out["head"]
    for row in card_rows(path.read_text(encoding="utf-8", errors="replace")):
        if row["kind"] == "title" and "title_n" not in out:
            out.update(title=row["text"].strip(), title_n=row["n"])
        elif row["kind"] == "part":
            into = []
            out["sections"].append({"n": row["n"], "name": row["text"].strip(), "lines": into})
        elif row["kind"] in ("line", "title"):
            into.append({"n": row["n"], "label": row["pre"].strip().lstrip("-* ").replace("**", "").strip(), "text": row["text"]})
    return out


def settings():
    """Every settings group, file by file: its name, its file's name in plain words, and what it holds now."""
    return [{"name": name, "file": f.name, "about": f.stem[3:].replace("_", " "), "value": value}
            for f in sorted(SETTINGS.glob("[0-9]*.json")) for name, value in json.loads(f.read_text(encoding="utf-8")).items()]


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


def one(kind, name):
    """One song, card or settings group, as it is now."""
    if kind == "song":
        return song(name, all_songs()[name])
    if kind == "setting":
        return next(s for s in settings() if s["name"] == name)
    if Path(name) not in tracked() or not name.endswith(".md"):
        sys.exit(f"no card {name!r} in the repo")
    return card(REPO / name)


def cast():
    """Every persona's card, to open by name."""
    files = [f for f in tracked() if f.suffix == ".md" and f.parent.parent == PEOPLE.relative_to(REPO) and f.name != "README.md"]
    return [{"crew": f.parent.name.replace("_", " "), "path": str(f), "title": card(REPO / f)["title"]} for f in files if (REPO / f).is_file()]


def folder_titles(paths):
    """Each folder with its head card's title (README.md or chapter.md), else its own name."""
    out = []
    for p in paths:
        title = Path(p).name.replace("_", " ") if p != "." else "GOPOD"
        for head in ("README.md", "chapter.md"):
            f = REPO / p / head
            if p != "." and f.is_file():
                found = re.search(r"^# (.+)$", f.read_text(encoding="utf-8"), re.M)
                if found:
                    title = found.group(1).strip()
                break
        out.append({"path": p, "title": title})
    return out


def menus():
    """The blocks page's menu groups (blocks_menus in the settings), plus who has a robot."""
    groups = next((s["value"] for s in settings() if s["name"] == "blocks_menus"), {})
    robot = []
    for f in tracked():
        if f.suffix == ".md" and f.parent.parent == PEOPLE.relative_to(REPO) and (REPO / f).is_file():
            found = re.search(r"^- robot:\s*(.+)$", (REPO / f).read_text(encoding="utf-8"), re.M)
            if found and not found.group(1).strip().lower().startswith("none"):
                robot.append(str(f))
    return dict(groups, robot=robot)


if __name__ == "__main__":
    if sys.argv[1:2] == ["folder"]:
        print(json.dumps(folder(sys.argv[2]), ensure_ascii=False))
    elif len(sys.argv) == 3:
        print(json.dumps(one(*sys.argv[1:]), ensure_ascii=False))
    else:
        print("const SHELF = " + json.dumps(shelf(), ensure_ascii=False) + ";")
        print("const CAST = " + json.dumps(cast(), ensure_ascii=False) + ";")
        print("const SETTINGS = " + json.dumps(settings(), ensure_ascii=False) + ";")
        print("const FOLDERS = " + json.dumps(folder_titles(folders(tracked())), ensure_ascii=False) + ";")
        print("const MENUS = " + json.dumps(menus(), ensure_ascii=False) + ";")
