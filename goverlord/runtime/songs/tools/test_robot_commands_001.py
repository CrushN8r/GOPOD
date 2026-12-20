"""The one command pipeline: every robot gets the command, the ones whose card has it do it, no match goes to the next."""
import contextlib
import io
import struct
import sys
import unittest
from pathlib import Path
from unittest import mock

sys.path.insert(0, str(Path(__file__).resolve().parent))
import robot_commands_001 as rc  # noqa: E402

sys.path.insert(0, str(rc.SCOUT_TOOL.parent))
import scout_move  # noqa: E402


def run(note, who=rc.ALL, step=None, live=True, how=None):
    with mock.patch.dict(rc.HOW, how or {}), contextlib.redirect_stdout(io.StringIO()) as out:
        return rc.run_command(note, who, step or {}, None, live), out.getvalue()


class RobotCommandTests(unittest.TestCase):
    def test_cards_and_bodies_agree(self):
        """what a card says its robot can do, its body has a way to do - and the other way round."""
        for bot in rc.robots():
            for command, bodies in rc.HOW.items():
                self.assertEqual(command in bot["can"], bot["body"] in bodies, f"{bot['name']}: {command}")
            self.assertLessEqual(set(bot["can"]), set(rc.HOW) | {"wake", "say"}, bot["name"])
        self.assertEqual(set(rc.NOTES.values()), set(rc.HOW))

    def test_every_robot_swivels(self):
        self.assertTrue(all("swivel" in bot["can"] for bot in rc.robots()))

    def test_all_robots_no_match_goes_on(self):
        went = []
        fake = {"arm lift": dict.fromkeys(("Vector", "Cozmo"), lambda bot, step, go: went.append(bot["key"]) or {"ok": True})}
        result, said = run("arm_cue", how=fake)
        self.assertTrue(result["ok"])
        self.assertEqual(sorted(went), [b["key"] for b in rc.robots() if b["body"] != "Scout"])
        self.assertEqual(said.count("no match, next robot"), 2)

    def test_no_answer_is_not_no_match(self):
        def how(bot, step, go):
            if bot["key"] == "cozmo_1":
                raise OSError("gone")
            return {"ok": True}
        result, said = run("nod", how={"nod": dict.fromkeys(("Vector", "Cozmo"), how)})
        self.assertFalse(result["ok"])
        self.assertIn("Cozmo 1 - not done", said)
        self.assertTrue(result["robots"]["cozmo_2"]["ok"])

    def test_one_robot(self):
        result, _ = run("sideways", who="brobot_1")
        self.assertEqual(result["robots"], {"brobot_1": {"ok": True, "no_match": True}})
        self.assertFalse(run("nod", who="brobot_9")[0]["ok"])

    def test_turns(self):
        vector, cozmo = rc.robot("brobot_1"), rc.robot("cozmo_1")
        self.assertLess(rc.turn(vector, 90)[0], 0)  # left: its left track goes back
        self.assertGreater(rc.turn(cozmo, -90)[0], 0)
        self.assertAlmostEqual(rc.turn(vector, 180)[1], 2 * rc.turn(vector, 90)[1], places=2)
        self.assertLess(rc.turn(vector, 360)[1], 10)

    def test_scout_requests(self):
        service, body = scout_move.request("swivel", "90", "1.0")
        angle, pace, most_ms, _ = struct.unpack("<ffif", body)
        self.assertEqual((service, round(angle, 3), pace, most_ms), ("/UtilNode/algo_roll", 1.571, 1.0, 10000))
        self.assertEqual([round(v, 3) for v in struct.unpack("<fff", scout_move.request("sideways", "-10")[1])], [-0.1, 0.0, 0.15])
        self.assertIn(b"image_night_mode\x01\x00\x00\x00", scout_move.request("night_vision", "on")[1])


if __name__ == "__main__":
    unittest.main()
