"""Saving from the blocks page: nothing changed, nothing written; one thing changed, only that is. Reads the real songs and
cards, and writes none of them."""
import copy
import difflib
import json
import unittest

import blocks_repo_001 as repo
import blocks_save_001 as save

CARD = "goverlord/wire_pod_overlay/chipper/gopod_probes/topic_clusters/personas/interns/git-repo.md"


def song_now(song_id="brobots_bingo"):
    s = copy.deepcopy(repo.one("song", song_id))
    return {k: s[k] for k in ("id", "stamp", "knobs", "title", "steps")}


def card_lines(card):
    head = ([{"n": card["title_n"], "text": card["title"]}] if "title_n" in card else []) + card["head"]
    return {"path": card["path"], "stamp": card["stamp"], "lines": head + [line for part in card["sections"] for line in [{"n": part["n"], "text": part["name"], "part": True}] + part["lines"]]}


def diff(files):
    """What's taken out and what's put in, file by file."""
    out = {}
    for path, text in files.items():
        lines = [d for d in difflib.unified_diff(path.read_text().split("\n"), text.split("\n"), lineterm="", n=0) if not d.startswith(("---", "+++", "@@"))]
        out[path.name] = lines
    return out


class Songs(unittest.TestCase):
    def test_nothing_changed(self):
        for s in repo.shelf():
            self.assertEqual(diff(save.save_song(song_now(s["id"]))), {"knobs.json": [], "story.md": []}, s["id"])

    def test_a_knob_and_a_line(self):
        s = song_now()
        say = next(x for x in s["steps"] if x["step"]["step_id"] == "host_say_0102")
        nap = next(x for x in s["steps"] if x["step"]["note"] == "nod")
        say["text"], nap["step"]["hold_seconds"] = "New words.", 9.5
        d = diff(save.save_song(s))
        self.assertEqual([x for x in d["story.md"] if x.startswith("+")], ["+> TEXT: New words."])
        self.assertEqual(len(d["story.md"]), 2)
        self.assertEqual([x for x in d["knobs.json"] if x.startswith("+")][0].count("9.5"), 1)
        self.assertLessEqual(len(d["knobs.json"]), 3)

    def test_take_out_copy_and_move(self):
        s = song_now()
        names = [x["step"]["step_id"] for x in s["steps"]]
        at = names.index("spot3_dizzy_0102")
        s["steps"].insert(at + 1, copy.deepcopy(s["steps"][at]))  # copied: the copy gets a name of its own
        s["steps"].pop(names.index("host_say_0301") + 1)
        files = save.save_song(s)  # reads back the same, and plays through, or it's refused
        steps = [x["step_id"] for x in json.loads(next(t for p, t in files.items() if p.name == "knobs.json"))["steps"]]
        self.assertEqual((steps.count("spot3_dizzy_0102"), steps.count("spot3_dizzy_0103"), len(steps)), (1, 1, len(names)))
        self.assertNotIn("host_say_0301", steps)
        s = song_now()
        s["steps"][at], s["steps"][at + 1] = s["steps"][at + 1], s["steps"][at]
        self.assertEqual(len(diff(save.save_song(s))["knobs.json"]), 2)

    def test_changed_since(self):
        with self.assertRaises(save.Refused):
            save.save_song({**song_now(), "stamp": "x"})

    def test_one_the_player_cant_play(self):
        s = song_now("brobots_ready")
        s["steps"][1]["step"]["note"] = "no_such_note"
        with self.assertRaises(save.Refused):
            save.save_song(s)


class Cards(unittest.TestCase):
    def now(self):
        return card_lines(repo.one("card", CARD))

    def test_nothing_changed(self):
        for path in repo.tracked():
            if path.suffix == ".md" and (repo.REPO / path).is_file() and repo.card(repo.REPO / path).get("title_n") is not None:
                for lines in diff(save.save_card(card_lines(repo.one("card", str(path))))).values():
                    self.assertEqual(lines, [], path)

    def test_one_line(self):
        c = self.now()
        line = next(x for x in c["lines"] if x.get("label") == "robot:")
        line["text"] = "Cozmo 2"
        self.assertEqual(list(diff(save.save_card(c)).values()), [["-- robot: Cozmo 1", "+- robot: Cozmo 2"]])

    def test_every_line_can_be_changed(self):
        for path in repo.tracked():
            if path.suffix == ".md" and (repo.REPO / path).is_file():
                card = repo.card(repo.REPO / path)
                for line in card["head"] + [x for part in card["sections"] for x in part["lines"]]:
                    self.assertFalse(line["label"] and not line["label"].endswith((":", ".", "#")) and not line["text"], (path, line))

    def test_take_out_and_add(self):
        c = self.now()
        at = next(i for i, x in enumerate(c["lines"]) if x.get("label") == "robot:")
        c["lines"].insert(at + 1, {**c["lines"][at], "text": "another"})
        gone = c["lines"].pop(at - 1)
        (d,) = diff(save.save_card(c)).values()
        self.assertIn("+- robot: another", d)
        self.assertEqual(len([x for x in d if x.startswith("-") and x.endswith(gone["text"])]), 1)

    def test_outside_the_repo(self):
        with self.assertRaises(save.Refused):
            save.save_card({"path": "../../x.md", "stamp": "", "lines": []})


if __name__ == "__main__":
    unittest.main()
