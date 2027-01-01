# The GOPOD WireOS project

- **words:** gopod wireos project, wireos project, robot os, boot screen, branding
- **ask:** What's the GOPOD WireOS project?
- **about:** the Brobots' own robot OS: WireOS with GOPOD branding
- **summary:** GOPOD WireOS: both Brobots run GOPOD's own WireOS - the CrushN8r logo as the first boot screen, each Brobot's own boot loop, GOPOD on the info screen | published as a GitHub Release download | done

---

## Is
WireOS, the open Vector OS, with GOPOD branding.

## Now
Done. Both Brobots run GOPOD WireOS: the CrushN8r logo as the first boot screen, each Brobot's own boot loop, GOPOD on the info screen (eyes untouched). Published as a Release download on the GOPOD repo; the branding lives on CrushN8r's forks of wire-os.

## Sleepy eyes
While a Brobot sleeps, every 8 to 25 seconds one eye (left or right) or both, at random, peek:
1. His head rises to level.
2. The eye, or both, opens with Vector's own native eye-open, from his wake-up animation.
3. That eye plays Vector's own eyes-open look-around, from his "look for faces" animation. The closed eye stays closed and moves with it.
4. The eye closes the same way it opened, played back.
5. His head goes back down to its sleeping angle.

Each peek is a real Vector animation, so the face glides between keyframes the way his native eyes do. There are six: left eye, right eye or both, two look-arounds (`anim_gopod_sleeppeek_left_01`, `_right_01`, `_both_01`, `_left_02`, `_right_02`, `_both_02`). A stir still plays on its own timing; a peek never covers one.

How it's made:
- `project/gopod/sleep_peeks/make_sleep_peeks.py` in the WireOS tree builds the six animation files from Vector's own animations (vector-animations-build).
- The sleeping behavior (`behaviorSleeping.cpp`) plays one at random between stirs. Its switches sit on the robot's web page under Sleeping.Behavior: `kSleepingEyePeeks` (on/off) and the interval between peeks.
- On a Brobot: the six files go in `/anki/data/assets/cozmo_resources/assets/animations/gopod/`, their six names go in the engine's list `/anki/data/assets/cozmo_resources/assets/anim_manifest.json` (each `{"name": ..., "length_ms": 5094}`), and the engine library `/anki/lib/libcozmo_engine.so` is swapped; then the robot's programs restart (`systemctl stop`, then `start`, `anki-robot.target`). No reinstall, no re-pairing. The original library and list are kept on the robot in `/data/gopod_before_peeks/`.
- The engine plays only what that list names: a peek file that's in place but not listed is "AnimNotFound" in the engine's log (`journalctl -u vic-engine`), and the Brobot sleeps without peeking.
- To see one right away (the animation program alone, list or not): on the robot's web page (port 8889), `consolefunccall?func=playanimation&args=anim_gopod_sleeppeek_left_01+1`.
- A full WireOS update takes the peeks off. Put the files, the list's six names and the library back after one.

## Backpack lights
At rest a Brobot's backpack shows his eye colour, so it changes with whoever answers from him. Vector's own lights (charging, listening, low battery, behaviour lights) show over it.
- In the animation program (`animBackpackLightComponent.cpp`): the eye colour is the lowest light source, set whenever the face's colour is set. The engine's "lights off" clears the engine's lights, so the eye colour shows under it.
- Each of the 3 lights can take its own colour: the robot's web page (port 8889) takes `consolefunccall?func=GopodBackpack&args=RRGGBB,RRGGBB,RRGGBB`, a source just above the eye colour, his eyes untouched; `args=clear` hands back to the eye colour.
- Aliases: `backpack1` / `backpack2` - backpack only, one colour or a cycle, `off` (dark until `on`); `leds1` / `leds2` - eyes and backpack, his saved eye colour snapshot first and put back after.
- On a Brobot: `/anki/bin/vic-anim`. A full WireOS update takes it off; put it back after one.
