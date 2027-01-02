# Scouts and Cozmos
- **words:** scout1-cam, scout2-cam, scout-cams, scout cams page, vision chip, runcam, runcam feed, camera fps, scout video, scout camera, scout live view, gonet, network map, which wifi, what's online, cozmo1, cozmo2, scout1, scout2, robot test run, cozmo run, scout run, cozmo wake call, scout wake call, scoutdanger, scoutvoices, scoutmic, cubes, cube lights, cozmo11, cozmo12, cozmo13, cozmo21, cozmo22, cozmo23, scouts, cozmos, moorebot scout, cozmo head nod, cozmo arm lift, cozmo eyes, cozmo looks, cozmo expressions, cozmo voices, cozmo mouth, cozmo mouth shapes, cozmo release, cozmo back, cozmo capture, cozmo phone app, t95find, t95make, t95write, t95 image, t95 card copy, guard robots, intern robots, GOPOD-dizzy, cozmo animations, cozmo clips, GOPOD-laugh, GOPOD-groan, GOPOD-happy, GOPOD-huh, GOPOD-snore, cozmo snore
- **ask:** What are the Scouts and Cozmos aliases?
- **about:** the terminal's aliases for the guards' and interns' robot bodies (~/.gopod_alias_lib/brobots.sh); their addresses sit in the private local_config.sh
- **summary:** The Scouts and Cozmos aliases: cozmo1, cozmo2 and cozmos, scout1, scout2 and scouts each play one step or a whole run - wake call, nods, arm lifts, sleeps, audio - or let a Cozmo go to a phone's Cozmo app (release) and take it back (capture); gonet maps every GOPOD device - its address, its Wi-Fi, whether it answers; t95find, t95make and t95write find the T95 bridge boxes, copy a T95 card to an image and put it on another card; scoutdanger, scoutvoices and scoutmic test the two Moorebot Scouts; cozmo11, cozmo12 and cozmo13 nod, lift the arm and talk on Cozmo 1 (Git Repo); cozmo21, cozmo22 and cozmo23 do the same on Cozmo 2 (Cache PYC).
- **folder:** required
---

## Tour
Every line a robot speaks goes the one way GOPOD speaks a chat answer on it - whoever wears the robot,
in their own voice, head up so the face shows - so GOPOD runs for the voice aliases.

1. The Scouts on? “scoutdanger” - the danger sound on Buzzer's Scout (PNFH), then Switch's (PNFT).
2. Then “scoutvoices” - each guard's voice from his own Scout: “test 1 2 3”, then “test 4 5 6”.
3. Their mics? “scoutmic” records both for 10 seconds (“scoutmic 20” for 20) into ~/.gopod_alias_lib/scouts/recordings/.
4. The Cozmos on, each on its own Wi-Fi? Cozmo 1 is Git Repo's (white), Cozmo 2 is Cache PYC's (silver).
5. “cozmo11” - Cozmo 1 nods, the Vectors' head-nod test; “cozmo21” for Cozmo 2.
6. “cozmo12” - Cozmo 1 raises the arm, holds it, lowers it; “cozmo22” for Cozmo 2.
7. “cozmo13” - Git Repo says “test 1 2 3” from Cozmo 1; “cozmo23” - Cache PYC says “test 4 5 6” from Cozmo 2.

8. A run: “cozmo1” alone - wake call, 1 s, 2 nods, 1 s, 1 arm lift, 1 s, then “Hello! I am Git Repo!”. “scout1” alone - wake call, 1 s, then Buzzer's hello.
9. One step: “cozmo1 2 nods”. Your own run: “cozmo2 wake 1 sleep 3 nods 2 arm lifts 1 audio” - the steps in the order typed.
10. Their eyes: “cozmos happy” - both Cozmos look happy for 10 s; “cozmo1 5 sleepy” - Cozmo 1 for 5 s. The wake call looks excited; a full run ends happy.
11. Their mouth: “cozmos mouth” - its eight shapes one after another: rest, MBP, FV, AA, EE, OH, L (tongue up), TH (tongue out).
12. A robot on your phone, and back: “robots-cozmos release” (one: “cozmo1 release”, “cozmo2 release”) - GOPOD
    lets go of the Cozmos and each one's T95 leaves its Wi-Fi, so the phone's Cozmo app is its only controller;
    join a Cozmo's Wi-Fi on the phone, open the Cozmo app. Finished: close the app, then “robots-cozmos capture”
    (or “cozmo1 capture”, “cozmo2 capture”) - its T95 joins its Wi-Fi again and GOPOD takes it back, eyes on. “robots-scouts release” - GOPOD stops checking the Scouts, speaking on them and
    warning they're gone; put one in phone mode - it makes its own Wi-Fi (robot-scout-<id>); join that on the phone
    and the Scout app finds it (the volume and the rest). Back on home Wi-Fi: “robots-scouts capture” - GOPOD finds
    them and speaks on them again. A GOPOD restart captures every Scout. “robots-vectors release” / “capture” - the
    Brobots let go (their own selves, the Vector app free) or held by GOPOD. “robots-all release” / “capture” - all six.
13. The T95 boxes: “t95find” - where each one is. Each is on the home Wi-Fi by its own chip (CRUSHN8R_2.4G, no cable)
    and on its Cozmo's Wi-Fi by its USB stick; the Wi-Fi driver and how to put it back:
    ~/.gopod_alias_lib/t95/wifi/README.md. A copy of a T95 card: power the box off, its card in the
    Jetson's reader, “t95make”. On a new card: that card alone in the reader, “t95write”, then boot a T95 with it
    and run “sh /root/gopod_t95_role.sh 2” on it (box 2, Cozmo 2).
14. “cubewave” - the 4 Cozmo cubes, a wave: each lit solid cyan in turn 1, 2, 3, 4, a pause, each off in turn, a
    pause, again (4 rounds; “cubewave 3” for 3). The cubes' lights: “cubes food” - every cube solid blue; “cubes off”; “cubes red” (green, blue, white, yellow, purple, cyan, pink);
    “cubes blink red”, “cubes spin green” (one corner going round). Add 1 or 2 for one Cozmo's cubes: “cubes off 2”.
15. Cozmo-Explore: “cozmo1 explore” - Cozmo 1 explores on its own for 60 s (“cozmo1 120 explore” for 120 s),
    then it goes home onto its charger. “cozmo1 home” ends it and sends it home; “cozmo1 stop” stops it where it is.
    It gets hungry 3 meals a day (7, 12 and 17 o'clock): hungry, each cube it finds comes in dark, energizes on its
    own, it turns until its camera sees the cube's cyan and drives up to it, and it eats it, with the Cozmo app's own
    feeding clips; 3 cubes are a meal. “cozmo1 seecube” - is a lit cube in its camera's sight (it doesn't move). Full, its cubes stay dark, so
    none is left on to drain. “cozmo1 dock” - set Cozmo 1 down in front of its charger, facing it, roughly a hand's length
    away (a little off to the side or slanted is fine): its camera finds the charger's icon, it lines itself up square in
    short legs, turns round and backs on, then goes to sleep; missed, it drives out and tries again. “cozmo1 dock aim” - no steps aside: it centres the
    icon, turns exactly round and backs straight at the middle of the charger's back wall. “cozmo1 docklook” -
    is the charger's icon in its sight, how far, square on or slanted (it doesn't move). “cozmo1 dockstep” - one look and
    its move, then it stops and says what it saw and did (no backing on): the dock, a step at a time. “cozmos meals” - how many each has eaten today. “cozmos feed” - hungry now: Cozmo 1
    eats all 4 cubes, a line per cube, goes home, then Cozmo 2. Each speaks as the intern who wears it (Cozmo 1 GIT REPO, Cozmo 2 CACHE PYC), in their own voice from GOPOD:
    "I'm hungry!", "Looking for food.", "I see food!", "Yum yum! Out my Bum!". The same as a song: “system-play cozmo-feed”. `feedwords` - Cozmo 1, then Cozmo 2, says all four, without moving.
    “mealtime” - a meal time now, Cozmo 1 then Cozmo 2: "Ding! Its 7am, breakfast meal time", then its meal - I'm
    hungry (on its charger), straight forward off it, looking for food, cube 1 lights up, it goes to it (small
    swivels to find it, no wide turns) and eats (yum yum), cubes 2 and 3 the same, home. “mealtime 2 17” - Cozmo 2, dinner (12 lunch). “cozmo1 meal” - the meal alone, no Ding.
16. Every device at once: “gonet” - the Jetson, the laptop, both Brobots, both T95s and their Cozmos, both Scouts:
    each one's address, which Wi-Fi it's on, and whether it answers.
17. The Cozmos' dizzy: “cozmos GOPOD-dizzy” - each Cozmo shakes the Cozmo's own dizzy clip, as the Bingo Test's
    countdowns have them.
18. The Cozmos' GOPOD clips - the Cozmo app's own, each with its own sound: “cozmo1 GOPOD-happy”, “cozmos 2 GOPOD-groan”.
    GOPOD-dizzy (the Cozmo's own dizzy shake, 2 s), GOPOD-laugh (the giggle), GOPOD-groan (1.5 s), GOPOD-happy (2.1 s), GOPOD-huh (0.5 s),
    GOPOD-snore (14.7 s, asleep). On the charger a clip's wheel moves are left out. They're the GOPOD- names in
    animation_vocab.json; the clips and sounds stay on this machine (~/.gopod_alias_lib/cozmos/anims).

## Steps
| Step | Cozmos | Scouts | Does |
|---|---|---|---|
| wake | yes | yes | finds the robot and holds it ready; a Cozmo asleep needs its arm lifted by hand first |
| [N] nods | yes | no | a nod, the wave call's golden speed and hold |
| [N] arm lifts | yes | no | an arm lift, the wave call's golden speed and hold |
| [N] sleeps | yes | yes | waits N seconds |
| [N] [look] | yes | no | the Cozmo's eyes for N seconds (10 if none), then neutral: neutral, happy, excitement, looking, blink, squint, sleepy, bored, skeptical, annoyed, confused, sad, alert |
| mouth | yes | no | the mouth's eight shapes, 1.5 s each |
| [N] GOPOD-[clip] | yes | no | a Cozmo app clip with its sound, played fully: GOPOD-dizzy, GOPOD-laugh, GOPOD-groan, GOPOD-happy, GOPOD-huh, GOPOD-snore |
| release | yes | no | GOPOD lets go of the Cozmo and its T95 leaves its Wi-Fi, so a phone's Cozmo app can connect; it stays released until back |
| capture | yes | no | its T95 joins its Wi-Fi again and GOPOD takes the Cozmo back, eyes on (back works too); the phone's Cozmo app has to be closed |
| [N] audio | yes | yes | “Hello! I am [persona name]!” in the persona's own voice |

## Commandments
1. cozmo1, a run on Cozmo 1 (Git Repo): [N] [step] ... in the order typed; no steps: the full run
2. cozmo2, the same on Cozmo 2 (Cache PYC)
3. cozmos, the same on Cozmo 1, then Cozmo 2
4. scout1, a run on Scout 1 (PNFH, Buzzer): wake, sleeps, audio; no steps: the full run
5. scout2, the same on Scout 2 (PNFT, Switch)
6. scouts, the same on Scout 1, then Scout 2
7. scoutdanger, the danger sound on both Scouts, PNFH then PNFT
8. scoutvoices, each guard's voice from his own Scout
9. scoutmic, both Scouts' mics at once: [seconds] (10 if none)
10. cozmo11 / cozmo21, the head nod on Cozmo 1 / Cozmo 2; prints OK and the Cozmo's battery
11. cozmo12 / cozmo22, the arm lift on Cozmo 1 / Cozmo 2; up, hold 1.2 s, down
12. cozmo13 / cozmo23, the intern's own voice with the Cozmo effects, from Cozmo 1 / Cozmo 2
13. A Cozmo takes one connection at a time: with the Cozmo phone app on it, its alias can't reach it
14. t95find, the T95 bridge boxes: FOUND t95-1 and its address on the home network, FOUND t95-2 through the Jetson's cable (its ssh entry, ssh t95-2)
15. t95make, the T95 card in the Jetson's reader copied to an image in ~/t95_images (it only reads the card)
16. t95write, the newest image on the one card in the reader: it shows the card and erases it after a YES
17. cubes, the Cozmo cubes' lights: off | food | a colour | blink [colour] | spin [colour] - [1|2] one Cozmo's cubes, else both
18. gonet, the network map: DEVICE, ADDRESS, WI-FI (a Cozmo shows the Wi-Fi it's joined to on its T95), ANSWERS - online or no answer
19. scout1-cam / scout2-cam, a Scout's camera live in a window (q closes it); nothing on the Scout moves
   - scout-cams.html (Wire-Pod's page, /scout-cams.html): four thumbnails - Scout 1, Scout 2, the RunCam and the
     Vision Chip (the Edge TPU's look at the selected camera, with the objects' boxes, what it sees and when).
     numpad + and - (or a click on a camera) pick the camera, round and round: + 1, 2, 3, 1; - 3, 2, 1, 3.
     Each camera has its own fps box, 3 to 30, changed on the fly. The Scouts' pictures come from their video
     (/CoreNode/h264, 30 a second), made 1280x720 here by ffmpeg, only while the page is open (from_video,
     video_width, video_height); the RunCam is scouts.cams.runcam (device, width, height, fps). It starts at
     scouts.cams.live_fps (5), and the Vision Chip looks every tpu_every_seconds (1.2) - in 10_robots.json.
     The page's words are on the system texts card (scout_cams.*); its look is css/gopod_scout_cams.css,
     its script js/gopod_scout_cams.js. The RunCam can't be in runcam/gostage-cam and on the page at once.
     A camera that isn't sending shows its placeholder - its name and why (not plugged in, in use, stopped) -
     and its picture again once it sends (state_every_seconds, live_within_seconds).
   - The feeds drain the Scouts' power: sending video keeps them working hard, and they run warm. They need
     better power to keep up the processing, and a way to lose the heat. Until then the Scouts' bodies are
     offline now and then - the page shows their placeholder while they're down.
20. GOPOD-dizzy is the Cozmo's own dizzy shake (a 5.4 s loop) cut at a head move that ends level, at 1.98 s, and
    played about 1% slower so it lasts 2 s, head level (0) at the end; a clip is cut and timed in animation_vocab.json
    (cozmo_cut_ms, cozmo_length_ms, cozmo_end_head_deg), never played faster
21. A Cozmo's sounds go at its own rate (cozmos.sound_rate, 22320): sent at any other rate, its bridge converts
    them first
22. A GOPOD clip, [N] GOPOD-[clip] in a cozmo1 / cozmo2 / cozmos run: its file and sound go to the Cozmo's bridge
    once, then it plays fully
23. robots-all-sleep puts the Cozmos to sleep snoring like the Brobots: GOPOD-snore's sound the way a sleeping Vector
    snores - one as it drops off, quiet a while (each robot its own: Cozmo 1 50 to 160 s, Cozmo 2 70 to 200 s), then a
    bout of 5 to 10 snores 1.5 to 5 s apart (cozmos.snore and brobot_sleep.snore_wait_seconds in 10_robots.json, both on
    the blocks page; volume 0.05); not while a peek has the head up and eyes open;
    until their next move or look (“cozmos nod” wakes them)
24. How loud a Cozmo's lines and clip sounds play: cozmos.volume in 10_robots.json (0.05, 1 is full), on the
    blocks page; it goes to the bridge with the helper (the file volume beside it), on the next capture or move

## Next
1. The Brobots set for the show? Go to brobots-settings.

[ALIAS-PLAY-STUDIO](../../ALIAS-PLAY-STUDIO.md) · [Brobots settings](../brobots-settings/README.md)
