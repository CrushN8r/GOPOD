#!/usr/bin/env python3
"""A song or a card from the blocks page -> its files' new text, with only what changed on the page changed: the rest stays as it's
written. Reads what the page sends (JSON) on stdin and writes nothing itself: it prints {"files": {path: text}}, or {"why": ...}
when it can't be saved. Wire-Pod writes the files (gopod_blocks_save.go), so system-undo holds every save."""
import json
import os
import re
import shutil
import subprocess
import sys
import tempfile
from collections import defaultdict
from pathlib import Path

from blocks_repo_001 import REPO, SONG_TOOLS, all_songs, card_rows, one, parse_control_story_list, stamp, tracked

READ = json.JSONDecoder().raw_decode
GAP = re.compile(r"[\s,:]*")


# the song engine, without its waits
DRY = "import runpy, sys, time; time.sleep = lambda s: None; sys.argv = sys.argv[1:]; sys.path.insert(0, sys.argv[0].rpartition('/')[0]); runpy.run_path(sys.argv[0], run_name='__main__')"


class Refused(Exception):
    pass


def dumps(value):
    return json.dumps(value, ensure_ascii=False)


def spans(text, at):
    """Where each value in the object or list at text[at] is: key (or number) -> (start, end), and where its bracket closes."""
    out, is_list, i = {}, text[at] == "[", at + 1
    while True:
        i = GAP.match(text, i).end()
        if text[i] in "]}":
            return out, i
        key = len(out)
        if not is_list:
            key, i = READ(text, i)
            i = GAP.match(text, i).end()
        end = READ(text, i)[1]
        out[key] = (i, end)
        i = end


def changed(text, at, new):
    """The object at text[at], saying what new says: a changed value changed in place, the rest as it's written."""
    old, end = READ(text, at)
    if old == new:
        return text[at:end]
    if list(old) != [k for k in new if k in old] or len([k for k in new if k in old]) != len(old):
        return dumps(new)
    out, last = [], at
    where, close = spans(text, at)
    for key, (a, b) in where.items():
        if old[key] != new[key]:
            out += [text[last:a], dumps(new[key])]
            last = b
    tail = text[last:close]
    more = "".join(f", {dumps(k)}: {dumps(v)}" for k, v in new.items() if k not in old)
    body = tail.rstrip()
    return "".join(out) + body + (more if old else more[2:]) + tail[len(body):] + text[close:end]


def same_steps(was, now):
    """For each step now, which step it was (its number), or None for a new one: the same name, its same turn."""
    places = defaultdict(list)
    for i, s in enumerate(was):
        places[s["step"]["step_id"]].append(i)
    return [places[s["step"]["step_id"]].pop(0) if places[s["step"]["step_id"]] else None for s in now]


def name_new(now, came):
    """Each new step its own name: the next free number after its kind's."""
    used = {s["step"]["step_id"] for s, i in zip(now, came) if i is not None}
    for s, i in zip(now, came):
        if i is None:
            name, n = re.fullmatch(r"(.*?)_?(\d*)", s["step"]["step_id"]).groups()
            n = int(n or 0)
            while s["step"]["step_id"] in used:
                n += 1
                s["step"]["step_id"] = f"{name}_{n:04d}"
            used.add(s["step"]["step_id"])


def new_knobs(text, knobs, was, now, came):
    top, _ = spans(text, 0)
    start, end = top["steps"]
    items, _ = spans(text, start)
    order = list(items.values())
    written = [dumps(s["step"]) if i is None else changed(text, order[i][0], s["step"]) for s, i in zip(now, came)]
    if came == list(range(len(was))):  # the same steps: each in its place
        gaps = [text[a[1]:b[0]] for a, b in zip(order, order[1:])]
    else:
        gaps = [text[order[0][1]:order[1][0]] if len(order) > 1 else ",\n    "] * (len(written) - 1)
    first, last = (text[start:order[0][0]], text[order[-1][1]:end]) if order else ("[", "]")
    steps = first + "".join(w + g for w, g in zip(written, gaps + [""])) + last
    text = text[:start] + steps + text[end:]
    return changed(text, 0, {**json.loads(text), **knobs}) + text[READ(text, 0)[1]:]


def new_story(text, title, was, now, came):
    """The story: each step's own lines move with it; what stands before a step (a section's heading) stays before it."""
    lines = text.split("\n")
    heads = [i for i, line in enumerate(lines) if re.match(r"^##\s+STEP\s+\S+", line.strip())]
    if [s["step"]["step_id"] for s in was] != [step_id for step_id, _ in parse_control_story_list(text)] or len(heads) != len(was):
        raise Refused("this song's story and steps aren't in the same order")
    before, own = [lines[:heads[0]] if heads else lines], []
    for i, at in enumerate(heads):
        end = heads[i + 1] if i + 1 < len(heads) else len(lines)
        mine = next((j for j in range(at + 1, end) if lines[j].startswith("#")), end)
        own.append(lines[at:mine])
        before.append(lines[mine:end])
    if title != one_title(text):
        before[0] = [f"# {title}" if line.startswith("# ") and line[2:].strip() == one_title(text) else line for line in before[0]]
    out, kept = [], iter(sorted(i for i in came if i is not None))
    gone = [i for i in range(len(was)) if i not in came]
    in_order = [i for i in came if i is not None] == sorted(i for i in came if i is not None)
    out += before[0]
    for s, i in zip(now, came):
        if i is None:
            out += [f"## STEP {s['step']['step_id']}"] + ["> TEXT: " * (n == 0) + t for n, t in enumerate(s["text"].split("\n")) if s["text"]] + [""]
            continue
        place = i if in_order else next(kept)  # headings stay where they stand when steps trade places
        while gone and gone[0] < place:
            out += before[gone.pop(0) + 1]
        out += words(own[i], was[i]["text"], s["text"]) + before[place + 1]
    for i in gone:
        out += before[i + 1]
    return "\n".join(out)


def one_title(text):
    title = re.search(r"^# (.+)$", text, re.M)
    return title.group(1).strip() if title else ""


def words(own, was, now):
    """A step's lines, with its words changed."""
    if was == now:
        return own
    said = [("> TEXT: " if n == 0 else "") + t for n, t in enumerate(now.split("\n"))] if now else ["> TEXT:"]
    at = next((i for i, line in enumerate(own) if line.strip().upper().startswith("> TEXT:")), None)
    if at is None:
        return own[:1] + said + own[1:]
    end = at + 1
    while end < len(own) and own[end].strip() and not own[end].strip().startswith((">", "#")):
        end += 1
    return own[:at] + said + own[end:]


def save_song(sent):
    folder = all_songs().get(sent["id"])
    if not folder:
        raise Refused("that song isn't on the shelf")
    knobs_file, story_file = folder / "knobs.json", folder / "story.md"
    if stamp(knobs_file, story_file) != sent["stamp"]:
        raise Refused("the song has changed since you opened it. Open it again")
    was, now = one("song", sent["id"]), sent["steps"]
    if not now:
        raise Refused("the song has no steps")
    for s in now:  # only the page's own note of which song a sound is from: a song knows its own
        if s["step"].get("from_song") == was["knobs"]["song_id"]:
            s["step"].pop("from_song")
    came = same_steps(was["steps"], now)
    name_new(now, came)
    files = {knobs_file: new_knobs(knobs_file.read_text(encoding="utf-8"), sent["knobs"], was["steps"], now, came),
             story_file: new_story(story_file.read_text(encoding="utf-8"), sent["title"], was["steps"], now, came)}
    check_song(folder, files, sent, now)
    return files


def check_song(folder, files, sent, now):
    """The new song, in a folder of its own: it says just what the page says, and the song engine plays it through, dry."""
    import blocks_repo_001 as repo
    with tempfile.TemporaryDirectory() as tmp:
        tmp = Path(tmp) / folder.name
        # every file a link: the song's sounds stay where they are
        shutil.copytree(folder, tmp, copy_function=os.symlink, ignore=shutil.ignore_patterns("runs", "zKnobs.*", "knobs.json", "story.md"))
        for f, text in files.items():
            (tmp / f.name).write_text(text, encoding="utf-8")
        read = repo.song(sent["id"], tmp)
        if [(s["step"], s["text"].strip()) for s in read["steps"]] != [(s["step"], "\n".join(t.strip() for t in s["text"].strip().split("\n"))) for s in now]:
            raise Refused("the song didn't read back the same")
        if read["knobs"].get("song_type") != "bingo_capture":
            return
        env = {**os.environ, "GOPOD_GOLDEN_SONG_DIR": str(tmp), "GOPOD_PLAY_LIVE": "0", "GOPOD_ALLOW_LIVE_ROBOT_SPEECH": "0", "GOPOD_GOLDEN_SUPPRESS_PROMOTE": "1"}
        played = subprocess.run([sys.executable, "-c", DRY, str(SONG_TOOLS / "golden_song_runner_001.py")], stdin=subprocess.DEVNULL, capture_output=True, text=True, timeout=60, env=env)
        said = (played.stdout + played.stderr).strip().splitlines() or ["no answer"]
        bad = re.findall(r"_DONE (\S+): ok=False", played.stdout)
        if played.returncode or bad:
            raise Refused("the song player can't play " + (", ".join(bad) or "it: " + said[-1][-200:]))


def save_card(sent):
    path = REPO / sent["path"]
    if Path(sent["path"]) not in tracked() or path.suffix != ".md":
        raise Refused("that card isn't in the repo")
    if stamp(path) != sent["stamp"]:
        raise Refused("the card has changed since you opened it. Open it again")
    rows = card_rows(path.read_text(encoding="utf-8"))
    came, out, at, start = set(), [], 0, "1. "
    here = {line["n"] for line in sent["lines"] if line.get("n") is not None}

    def keep(until):  # what isn't on the page, up to here, stays (a line taken off the page doesn't)
        nonlocal at
        while at < until:
            if rows[at]["kind"] == "kept":
                out.append(rows[at]["text"])
            at += 1

    for i, line in enumerate(sent["lines"]):
        n, text = line.get("n"), line["text"].strip()
        if n is None or n in came:  # a new line: as the one it was made from, right under the line before it
            like = rows[n] if n is not None else {"pre": "## " if line.get("part") else start}
            out.append(like["pre"] + text)
            continue
        came.add(n)
        if n >= at:
            # a line moved down leaves no gap behind: only lines not used further down are passed
            keep(n)
            at = n + 1
        row = rows[n]
        if row["kind"] == "line":  # a new line starts as its neighbour does: a dash, a number or nothing
            start = re.match(r"\s*(?:(?:[-*]|\d+\.)\s+)?", row["pre"]).group()
        out.append(row["pre"] + (row["text"] if text == row["text"].strip() else text) + row["end"])
    keep(len(rows))
    if came != {r["n"] for r in rows if r["kind"] != "kept"} or len(sent["lines"]) != len(came) or not here:
        out = numbered(out)
    return {path: "\n".join(out)}


def numbered(lines):
    """Each section's numbered lines counted from 1 again."""
    out, n = [], 0
    for line in lines:
        if line.startswith("#"):
            n = 0
        found = re.match(r"^(\s*)\d+\.(\s.*)$", line)
        if found:
            n += 1
            line = f"{found.group(1)}{n}.{found.group(2)}"
        out.append(line)
    return out


if __name__ == "__main__":
    sent = json.load(sys.stdin)
    try:
        files = (save_song if sent["kind"] == "song" else save_card)(sent)
        files = {str(f): text for f, text in files.items() if f.read_text(encoding="utf-8") != text}
        print(json.dumps({"files": files}, ensure_ascii=False))
    except (Refused, subprocess.TimeoutExpired) as why:
        print(json.dumps({"why": str(why)}, ensure_ascii=False))
