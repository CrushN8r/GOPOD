# Brobots settings
- **words:** backpack1, backpack2, backpack lights, leds1, leds2, duo-reboot, brobots-reboot-ready, reboot ready, robots-all-sleep, sleep all, every robot to sleep, system-wake-all, wake all, reboot both, allcubes, all cubes off, every cube off, gohome, go home, back to the charger, return to charger, dock, gofps, vcube1, vcube2, vcubes, vector cube, gopower, frame rate, 30 fps, 60 fps, performance profile, balanced, normal, high, brobots hot, brobots hyper, mouth1, mouth2, mouths, brobot mouth, mouth on, mouth off, mouth shapes
- **ask:** What are the Brobots settings aliases?
- **about:** the terminal's 1.6-rebuild switches for the Brobots (~/.gopod_alias_lib/brobots.sh), set over the network - both Brobots, or one (1|2); a Brobot on WireOS says so and is skipped; and the Brobots' mouths, from their own WireOS build
- **summary:** The Brobots settings aliases: gofps sets the face's frame rate (30 or 60, after a reboot), gopower sets the performance profile (normal, balanced, high), mouth1, mouth2 and mouths turn a Brobot's mouth on or off and have it talk, backpack1 and backpack2 light his backpack only, leds1 and leds2 his eyes and backpack.
- **folder:** required
---

## Tour
1. Set once for the show: “gofps 30” - cooler, calmer, easier on the battery; reboot the Brobots for it.
2. Then “gopower balanced” - the show's profile; no reboot.
3. Not sure what they're on? “gofps” and “gopower” alone say.
4. Their mouths: “mouth1” - Brobot 1 says a test line; “mouth2 hello everybody” - Brobot 2 says your words; “mouths shapes” - the eight mouth shapes, one by one; “mouths off”, “mouths on” - both.
5. Their backpack lights: “backpack1 cycle” - Brobot 1's backpack through every colour, his eyes as they are; “leds2 blue” - Brobot 2's eyes and backpack blue for 10 s, then his own colour back.

## Commandments
1. gofps, the face's frame rate: 30|60 [1|2] - after the Brobot reboots; alone: what each is set to
2. gopower, the performance profile: normal (533 MHz, the least battery) | balanced (729 MHz) | high (1.26 GHz, hotter) [1|2] - at once; alone: what each is on
3. mouth1 / mouth2, Brobot 1's / Brobot 2's mouth while it speaks: on | off | shapes (the eight, 1.5 s each), or the words to say; alone: a test line. Off lasts until it restarts
4. mouths, the same on Brobot 1, then Brobot 2
5. leds1 / leds2, Brobot 1's / Brobot 2's eye colour, and his backpack with it: red | orange | yellow | green | teal | blue | purple | pink | white (10 s) | cycle (each, 3 s); his saved eye colour is snapshot first and put back after
6. backpack1 / backpack2, Brobot 1's / Brobot 2's backpack lights only, his eyes stay as they are: the same colours (10 s) | cycle; then back to his eye colour; off - dark until on gives it back to his eye colour. Vector's own lights (charging, listening, low battery) show over it
7. vcube1 / vcube2, Brobot 1's Vector cube 1 / Brobot 2's Vector cube 2: blip (alone: connects it, red then green) | flash | off | connect
8. vcubes, the same on Vector cube 1, then Vector cube 2
9. allcubes off, every cube's lights off: the Cozmos' cubes (four, up to three on a Cozmo at once), then the one Vector cube
10. gohome, the Brobots back to their chargers by themselves (Vector's own dock move, best with the charger in sight): [1|2]; gohome off [1|2] drives off it. gohome alone (both): home, then robots-all-sleep
11. duo-reboot, the first few minutes: it waits until GOPOD is ready, then the Duo Reboot song - the guards' security sweep, both Brobots rebooted from 0 together while both Cozmos sing the 2001 opening and the cubes wave 2 rounds, Brobots Ready once both are back (it starts with the wake); then the duo weather, once; then nothing - auto-play starts the game. Each line with its time
12. robots-all-sleep [hours], every robot to sleep: the Brobots asleep on their chargers, snoring (Vector's own snores, a bout every 60 to 180 s for Brobot 1 and 80 to 220 s for Brobot 2 instead of every 45 to 90 minutes, each robot his own so they don't fall in step: brobot_sleep.snore_wait_seconds in 10_robots.json, on the blocks page, set on each Brobot until his next reboot; held until system-wake-all, or the hours - 3.5 if none - run out), the Cozmos head down, eyes shut, snoring until their next move; the Scouts have no sleep of their own
13. system-wake-all, the Brobots out of that sleep; a Cozmo wakes on its next move
14. brobots-reboot-ready, Brobots Ready with a reboot: it waits until GOPOD is ready, then the guards' security sweep, both Brobots rebooted from 0 together (their GOPOD WireOS boot), Brobots Ready once both are back; no Cozmos, no weather (the song 14_brobots_reboot_ready)

## From the chat
1. gofps, typed as “system-alias gofps ...”
2. gopower, typed as “system-alias gopower ...”

## Next
1. Ready to play? Go to songs.

[Start and Wire-Pod](../start-and-wire-pod/README.md) · [ALIAS-PLAY-STUDIO](../../ALIAS-PLAY-STUDIO.md) · [Songs](../songs/README.md)
