# Cozmo feed

**Status:** WIP
- **summary:** Hungry Cozmos: Cozmo 1 explores, finds its dead cubes, each energizes on its own and it eats it (the Cozmo app's own feeding), until every cube is eaten, then goes home; then Cozmo 2.
- **folder:** drop-in

---

Play it: `system-play cozmo-feed` in the Brobots chat (add `dry` to try it without the robots).

Each Cozmo speaks as the intern who wears it (their persona card): Cozmo 1 GIT REPO, Cozmo 2 CACHE PYC, in
their own voices, as in chat. Their words (`say` in global_knobs.json moves.explore): "I'm hungry!",
"Looking for food.", "I see food!", "Yum yum! Out my Bum!" - GOPOD makes them.

1. **Hungry:** each Cozmo is hungry now, whatever the hour, until it has eaten every cube
   (`feed_cubes`, 4, in [global_knobs.json](../global_knobs.json) moves.explore). "I'm hungry!", still on its charger.
2. **Off the charger:** straight forward, no wandering. "Looking for food." Its cubes are called at once, cube 1 first.
3. **Cube 1 lights up:** its four corners pulse cyan. Cozmo looks for it with small swivels, left and right, never a
   wide turn, and at each stop blinks the cube - a picture dark, a picture lit: the piece that lit up is the cube.
   "I see food!" - it goes up to it in short checked steps, head level far off and down near, puts its lift on it:
   "Yum yum! Out my Bum!" Not seen after its swivels: it eats where it is.
4. **Cozmo eats it:** the app's own eating, the cube draining a corner at a time. Then the next cube, the same,
   until every cube is eaten - the last eat is the "fully full" one.
5. **Go home:** every cube eaten, or its time up (`feed_seconds`, 240): back where it started and onto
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
