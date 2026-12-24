# Explore

**Status:** WIP
- **summary:** The Cozmos explore alongside the Vectors: they wander, swivel, stop at edges, find their cubes and eat one shaken until solid blue; the Vectors explore on their own.

---

The Cozmos explore for a minute, then the song lets go of the Vectors so they explore on their own.
Play it: `system-play cozmo-explore` in the Brobots chat (add `dry` to try it without the robots).

1. **The Cozmos** (GOPOD drives them; their free play lived in the phone app): off the charger
   first, then at random - a look around (head up or down), a short drive, a swivel on the spot
   either way, a rest.
2. **An edge stops it:** the cliff sensor stops the wheels at once; it backs off and turns away.
   Picked up: it stops, and its explore ends.
3. **Cubes:** a cube that shows up is connected, dark.
4. **A cube is food:** shake it - each shake lights one more corner blue; solid blue, the Cozmo eats it - happy eyes and a munch - and it goes dark again.
5. **One connection each:** the explore is a command to each Cozmo's helper on its T95 box
   (`cozmo_keep.py explore`), which already holds the connection.
6. **It ends** after its time (`seconds` in [knobs.json](knobs.json)), or with `explore_stop`.
7. **The Vectors** explore on their own once the song ends and GOPOD lets go of them.

Run it on the floor or with edge guards: a table edge is the one real risk. The Cozmos find their
cubes by radio, not by sight: PyCozmo has no cube recognition through the camera.

---

## SECTION: OPENER

## STEP reporter_gap_0101

> TEXT:

---

## SECTION: EXPLORE

## STEP explore_0201

> TEXT:

## STEP reporter_gap_0202

> TEXT:

---

## SECTION: CLOSING

## STEP brobots_exit_0301

> TEXT:
