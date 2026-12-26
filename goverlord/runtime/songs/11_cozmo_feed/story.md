# Cozmo feed

**Status:** WIP
- **summary:** Hungry Cozmos: Cozmo 1 explores, finds its dead cubes, each energizes and it eats it, until every cube is eaten; then Cozmo 2.

---

Play it: `system-play cozmo-feed` in the Brobots chat (add `dry` to try it without the robots).

1. **Hungry:** each Cozmo is hungry now, whatever the hour, until it has eaten every cube
   (`feed_cubes`, 4, in [global_knobs.json](../global_knobs.json) moves.explore).
2. **Explore:** off the charger, then a look around, short drives, swivels; an edge stops it and
   it backs away.
3. **A dead cube:** a cube that shows up is taken in dark. Tap or shake a cube to wake it.
4. **It energizes:** its corners fill blue one by one, then it flashes.
5. **Cozmo eats it:** a munch per corner - head down, lift up - and the cube drains dark; happy eyes.
   Then it lets that cube go, so the next one can come (a Cozmo holds three at once; there are four).
6. **Full:** every cube eaten, happy eyes - or its time is up (`feed_seconds`, 180). Then Cozmo 2.

The Cozmos find their cubes by radio, not by sight: PyCozmo has no cube recognition through the camera.

---

## SECTION: COZMO 1

## STEP spot3_explore_0101

> TEXT:

---

## SECTION: COZMO 2

## STEP spot4_explore_0201

> TEXT:

---

## SECTION: CLOSING

## STEP brobots_exit_0301

> TEXT:
