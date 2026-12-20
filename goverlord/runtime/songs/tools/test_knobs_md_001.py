"""A song's knobs.json and zKnobs.md: the one changed last is right."""
import json
import os
import tempfile
import unittest
from pathlib import Path

from knobs_envelope_001 import load_knobs_envelope
from knobs_md_001 import knobs_from_md, md_from_knobs

OLD, NEW = ({"song_id": "x", "steps": [{"step_id": "host_say_0001", "note": "say_turn", "speed": n}]} for n in (1, 2))


class Settle(unittest.TestCase):
    def play(self, knobs_at, md_at):
        with tempfile.TemporaryDirectory() as tmp:
            song = Path(tmp)
            (song / "knobs.json").write_text(json.dumps(NEW))
            (song / "zKnobs.md").write_text(md_from_knobs(OLD))
            os.utime(song / "knobs.json", (knobs_at, knobs_at))
            os.utime(song / "zKnobs.md", (md_at, md_at))
            played = load_knobs_envelope(song)[1]
            self.assertEqual(played, knobs_from_md((song / "zKnobs.md").read_text()))
            self.assertEqual(played, json.loads((song / "knobs.json").read_text()))
            return played

    def test_an_update_is_played(self):
        self.assertEqual(self.play(knobs_at=200, md_at=100), NEW)

    def test_a_hand_edit_is_played(self):
        self.assertEqual(self.play(knobs_at=100, md_at=200), OLD)


if __name__ == "__main__":
    unittest.main()
