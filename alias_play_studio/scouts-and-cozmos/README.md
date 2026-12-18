# Scouts and Cozmos
- **words:** scoutdanger, scoutvoices, scoutmic, cozmonod, cozmoarm, cozmovoices, scouts, cozmos, moorebot scout, cozmo head nod, cozmo arm lift, cozmo voices, guard robots, intern robots
- **ask:** What are the Scouts and Cozmos aliases?
- **about:** the terminal's aliases for the guards' and interns' robot bodies (~/.gopod_alias_lib/brobots.sh); their addresses sit in the private local_config.sh
- **summary:** The Scouts and Cozmos aliases: scoutdanger, scoutvoices and scoutmic test the two Moorebot Scouts; cozmonod and cozmoarm do the Vectors' head nod and arm lift on the two Cozmos; cozmovoices plays each intern's voice from their own Cozmo.
---

## Tour
1. The Scouts on? “scoutdanger” - the danger sound on Buzzer's Scout (PNFH), then Switch's (PNFT).
2. Then “scoutvoices” - each guard's voice from his own Scout: “test 1 2 3”, then “test 4 5 6”.
3. Their mics? “scoutmic” records both for 10 seconds (“scoutmic 20” for 20) into ~/.gopod_alias_lib/scouts/recordings/.
4. The Cozmos on, each on its own Wi-Fi? “cozmonod” - both nod, the Vectors' head-nod test.
5. Then “cozmoarm” - both raise the arm, hold it, lower it.
6. One Cozmo only? Add git or cache: “cozmonod git”, “cozmoarm cache”.
7. Their voices? “cozmovoices” - Git Repo says “test 1 2 3” from his Cozmo, then Cache PYC says “test 4 5 6” from hers.

## Commandments
1. scoutdanger, the danger sound on both Scouts, PNFH then PNFT
2. scoutvoices, each guard's voice from his own Scout
3. scoutmic, both Scouts' mics at once: [seconds] (10 if none)
4. cozmonod, the head nod on both Cozmos: [git|cache] for one; prints OK and each Cozmo's battery
5. cozmoarm, the arm lift on both Cozmos: [git|cache] for one; up, hold 1.2 s, down
6. cozmovoices, each intern's voice from their own Cozmo, Git Repo then Cache PYC
7. A Cozmo takes one connection at a time: with the Cozmo phone app on it, its alias can't reach it

## Next
1. The Brobots set for the show? Go to brobots-settings.

[ALIAS-PLAY-STUDIO](../../ALIAS-PLAY-STUDIO.md) · [Brobots settings](../brobots-settings/README.md)
