# Cozmo meal time

**Status:** WIP
- **summary:** Meal time: each Cozmo hears its meal call, then has its meal - straight off the charger to its cubes, one after another, and home; Cozmo 1, then Cozmo 2.
- **folder:** drop-in

---

Play it: `system-play cozmo-mealtime` in the Brobots chat (add `dry` to try it without the robots); on the blocks
page, the shelf's song block. The alias `mealtime` does the same, at any meal hour (`mealtime 2 17`).

Each Cozmo speaks as the intern who wears it (their persona card), in their own voice. Its meal's words
(`say` in [global_knobs.json](../global_knobs.json) moves.explore): "I'm hungry!", "Looking for food.", "I see food!",
"Yum yum! Out my Bum!".

1. **The meal call:** "Ding! Its 7am, breakfast meal time".
2. **Hungry:** "I'm hungry!", still on its charger.
3. **Off the charger:** straight forward, no wandering. "Looking for food."
4. **Cube 1 lights up:** its cubes are called at once, cube 1 first. Cozmo looks for it with small swivels, left
   and right, never a wide turn; seen, "I see food!" and it goes up to it.
5. **It eats:** "Yum yum! Out my Bum!", the cube draining a corner at a time.
6. **Cubes 2 and 3:** the same - a meal is `bites` (3) cubes.
7. **Home:** back onto its charger. Then Cozmo 2.

A cube it can't see after its small swivels: it eats where it is. A Cozmo picked up stops where it is.

## SECTION: COZMO 1

## STEP spot3_say_0101

> TEXT: Ding! Its 7am, breakfast meal time

## STEP spot3_explore_0102

> TEXT:

---

## SECTION: COZMO 2

## STEP spot4_say_0201

> TEXT: Ding! Its 7am, breakfast meal time

## STEP spot4_explore_0202

> TEXT:
