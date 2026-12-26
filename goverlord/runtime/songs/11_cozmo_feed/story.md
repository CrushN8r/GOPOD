# Cozmo feed

**Status:** WIP
- **summary:** Hungry Cozmos: Cozmo 1 explores, finds its dead cubes, each energizes on its own and it eats it (the Cozmo app's own feeding), until every cube is eaten, then goes home; then Cozmo 2.

---

Play it: `system-play cozmo-feed` in the Brobots chat (add `dry` to try it without the robots).

Each Cozmo speaks as the intern who wears it (their persona card): Cozmo 1 GIT REPO, Cozmo 2 CACHE PYC, in
their own voices, as in chat. Their words (`say` in global_knobs.json moves.explore): "I'm hungry!",
"Looking for food.", "I see food!", "Yum yum! Out my Bum!" - GOPOD makes them.

1. **Hungry:** each Cozmo is hungry now, whatever the hour, until it has eaten every cube
   (`feed_cubes`, 4, in [global_knobs.json](../global_knobs.json) moves.explore). It lets go of the
   cubes it holds first, so all four show up.
2. **Explore:** off the charger, "I'm hungry!" and it asks for food (the Cozmo app's own clip); "Looking for food.", then a look around,
   short drives, swivels and the app's own searching; an edge stops it and it backs away.
3. **A dead cube:** a cube that shows up is taken in dark. Cozmo sees it (the app's own reaction).
4. **It energizes on its own:** its four corners pulse cyan. Cozmo turns, and at each stop blinks the
   cube - a picture dark, a picture lit: the piece that lit up is the cube. "I see food!" - it
   reacts to seeing it and goes up to it in short checked steps, head level far off and down near. The
   cube is full; Cozmo reacts to it full and puts its lift on it: "Yum yum! Out my Bum!" Not seen in a full turn: it eats where it is.
5. **Cozmo eats it:** the app's own eating, the cube draining a corner at a time. Then it lets that
   cube go and asks for the next: hungry 2 of 4, 3 of 4, 4 of 4 - the last eat is the "fully full" one.
6. **Go home:** every cube eaten, or its time up (`feed_seconds`, 240): back where it started and onto
   the charger. Then Cozmo 2.

The Cozmos find their cubes by radio, then by the camera: the cube blinked, the piece that lit up in its colour (OpenCV on the T95).
`cozmo1 seecube` checks what it sees without moving. A cube that never shows up is asleep or flat.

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
