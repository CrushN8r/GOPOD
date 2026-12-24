# Explore

**Status:** WIP
- **summary:** The Cozmos explore alongside the Vectors: they wander, stop at edges, light their cubes when they find them; the Vectors explore on their own.

---

The Cozmos explore alongside the Vectors. Not built yet: the steps below only open and close it.

1. **The Vectors** explore on their own: their own free play, off the charger, once GOPOD lets go
   of them. Nothing to drive.
2. **The Cozmos** have no free play of their own (it lived in the phone app), so GOPOD drives them:
   a look around (head up and down), a short drive or turn at random, again, for a set time.
3. **An edge stops it:** the Cozmo's cliff sensor stops the wheels at once, backs off and turns
   away. Picked up: it stops.
4. **Cubes light up:** any of its light cubes that is on and near gets connected and lit as soon as
   it is found.
5. **One connection each:** a Cozmo takes one connection, and its helper on its T95 box already
   holds it, so explore, cube lights and stop are new commands to that helper, not a second program.
6. **It ends** after its time, with `stop run` or 000: the wheels stop and the Cozmo goes back to
   its normal eyes.

Who explores: the robots in the lineup, the same as the wave call (`lineup` in
[knobs.json](knobs.json)); a spot with no robot sits it out. Run it on the floor or with edge
guards: a table edge is the one real risk.

What pycozmo gives for it, on the T95 boxes: `drive_wheels`, `set_head_angle`, `move_lift`,
`stop_all_motors`, the cliff event (`EvtCliffDetectedChange`), and the cube packets (`ObjectConnect`,
`CubeId`, `CubeLights`).

---

## SECTION: OPENER

## STEP reporter_gap_0101

> TEXT:

---

## SECTION: CLOSING

## STEP brobots_exit_0201

> TEXT:
