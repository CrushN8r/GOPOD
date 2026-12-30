# Explore

**Status:** WIP
- **summary:** The Cozmos explore alongside the Vectors: they wander, swivel, stop at edges, and when it's mealtime eat the cubes they find; the Vectors explore on their own.
- **folder:** drop-in

---

The Cozmos explore for a minute, then the song lets go of the Vectors so they explore on their own.
Play it: `system-play cozmo-explore` in the Brobots chat (add `dry` to try it without the robots).

1. **The Cozmos** (GOPOD drives them; their free play lived in the phone app): off the charger
   first, then at random - a look around (head up or down), a short drive, a swivel on the spot
   either way, a rest.
2. **An edge stops it:** the cliff sensor stops the wheels at once; it backs off and turns away.
   Picked up: it stops, and its explore ends.
3. **Cubes:** hungry (a meal is due: 7, 12 and 17 o'clock), a cube that shows up is taken in dark; full, cubes aren't taken and stay dark.
4. **A cube is food:** it energizes - its corners fill blue, it flashes - and the Cozmo eats it, a munch per corner as it drains; 3 cubes are a meal. The hungry-now version is the Cozmo feed song (11_cozmo_feed).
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
