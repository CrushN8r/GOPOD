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
While a Brobot sleeps, every 8 to 25 seconds one eye (left or right, at random) peeks:
1. His head rises to level.
2. One eye opens with Vector's own native eye-open, from his wake-up animation.
3. That eye plays Vector's own eyes-open look-around, from his "look for faces" animation. The closed eye stays closed and moves with it.
4. The eye closes the same way it opened, played back.
5. His head goes back down to its sleeping angle.

Each peek is a real Vector animation, so the face glides between keyframes the way his native eyes do. There are four: left or right eye, two look-arounds (`anim_gopod_sleeppeek_left_01`, `_right_01`, `_left_02`, `_right_02`). A stir still plays on its own timing; a peek never covers one.

How it's made:
- `project/gopod/sleep_peeks/make_sleep_peeks.py` in the WireOS tree builds the four animation files from Vector's own animations (vector-animations-build).
- The sleeping behavior (`behaviorSleeping.cpp`) plays one at random between stirs. Its switches sit on the robot's web page under Sleeping.Behavior: `kSleepingEyePeeks` (on/off) and the interval between peeks.
- On a Brobot: the four files go in `/anki/data/assets/cozmo_resources/assets/animations/gopod/`, and the engine library `/anki/lib/libcozmo_engine.so` is swapped. No reinstall, no re-pairing. The original library is kept on the robot in `/data/gopod_before_peeks/`.
- To see one right away: on the robot's web page (port 8889), `consolefunccall?func=playanimation&args=anim_gopod_sleeppeek_left_01+1`.
- A full WireOS update takes the peeks off. Put the files and the library back after one.
