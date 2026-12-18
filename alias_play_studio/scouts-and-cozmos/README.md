# Scouts and Cozmos
- **words:** scoutdanger, scoutvoices, scoutmic, cozmo11, cozmo12, cozmo13, cozmo21, cozmo22, cozmo23, scouts, cozmos, moorebot scout, cozmo head nod, cozmo arm lift, cozmo voices, guard robots, intern robots
- **ask:** What are the Scouts and Cozmos aliases?
- **about:** the terminal's aliases for the guards' and interns' robot bodies (~/.gopod_alias_lib/brobots.sh); their addresses sit in the private local_config.sh
- **summary:** The Scouts and Cozmos aliases: scoutdanger, scoutvoices and scoutmic test the two Moorebot Scouts; cozmo11, cozmo12 and cozmo13 nod, lift the arm and talk on Cozmo 1 (Git Repo); cozmo21, cozmo22 and cozmo23 do the same on Cozmo 2 (Cache PYC).
---

## Tour
1. The Scouts on? “scoutdanger” - the danger sound on Buzzer's Scout (PNFH), then Switch's (PNFT).
2. Then “scoutvoices” - each guard's voice from his own Scout: “test 1 2 3”, then “test 4 5 6”.
3. Their mics? “scoutmic” records both for 10 seconds (“scoutmic 20” for 20) into ~/.gopod_alias_lib/scouts/recordings/.
4. The Cozmos on, each on its own Wi-Fi? Cozmo 1 is Git Repo's (white), Cozmo 2 is Cache PYC's (silver).
5. “cozmo11” - Cozmo 1 nods, the Vectors' head-nod test; “cozmo21” for Cozmo 2.
6. “cozmo12” - Cozmo 1 raises the arm, holds it, lowers it; “cozmo22” for Cozmo 2.
7. “cozmo13” - Git Repo says “test 1 2 3” from Cozmo 1; “cozmo23” - Cache PYC says “test 4 5 6” from Cozmo 2.

## Commandments
1. scoutdanger, the danger sound on both Scouts, PNFH then PNFT
2. scoutvoices, each guard's voice from his own Scout
3. scoutmic, both Scouts' mics at once: [seconds] (10 if none)
4. cozmo11 / cozmo21, the head nod on Cozmo 1 / Cozmo 2; prints OK and the Cozmo's battery
5. cozmo12 / cozmo22, the arm lift on Cozmo 1 / Cozmo 2; up, hold 1.2 s, down
6. cozmo13 / cozmo23, the intern's own voice with the Cozmo effects, from Cozmo 1 / Cozmo 2
7. A Cozmo takes one connection at a time: with the Cozmo phone app on it, its alias can't reach it

## Next
1. The Brobots set for the show? Go to brobots-settings.

[ALIAS-PLAY-STUDIO](../../ALIAS-PLAY-STUDIO.md) · [Brobots settings](../brobots-settings/README.md)
