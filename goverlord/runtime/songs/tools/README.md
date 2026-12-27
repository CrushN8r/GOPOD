# song tools

- **summary:** The song tools: the engine that plays the songs, and its helpers.
- **folder:** required

---

| File | What it does |
|---|---|
| `golden_song_runner_001.py` | The engine: plays a song live or dry. `pha0b` and `system-start bingo-test` run it. |
| `robot_commands_001.py` | The one command pipeline: an arm lift, nod, look, swivel, sideways or night vision goes to every robot; no match, next robot. `robots` runs it. |
| `print_song_score_001.py` | Prints a song's score, every step in order. `score` runs it. |
| `run_robot_control_song_001.py` | The arm, nod and live-weather moves `phcal` uses. |
| `knobs_envelope_001.py` | Picks a song's active knobs file. |
| `song_dialogue_normalizer_001.py` | Reads a song's lines from `story.md` for the score. |
| `song_robots_001.py` | The robots' side of a song: speech clean-up, pronunciation, the robot calls and a page voice when a robot isn't there. |
| `speech_math_flatten_001.py` | Turns math into words a robot can say. |
| `test_golden_song_animation_lock_001.py` | Tests for the engine. |
