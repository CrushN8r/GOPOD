# Duo Reboot

**Status:** WIP
- **summary:** The first few minutes: the security sweep, both Brobots rebooted from 0 together while the Cozmos sing the 2001 opening and the cubes wave, then Brobots Ready once both are back.
- **folder:** drop-in

---

Play it: the alias `duo-reboot` (it waits until GOPOD is ready, plays this, then asks both Brobots the
weather); or `system-play duo_reboot` in the Brobots chat; on the blocks page, the shelf's song block.

1. **The security sweep:** the guards check both Brobots, as every run starts - "Clear to proceed."
2. **Reboot:** both Brobots rebooted from 0 together. Meanwhile both Cozmos sing the 2001 opening (our own
   30 s version, `awakening_theme.wav`, made by `make_awakening_theme.py` - the music is public domain) and
   the cubes wave 2 rounds. The song waits until Wire-Pod reaches both Brobots again (up to 5 minutes) and
   the singing and the wave are done; a Brobot not back, the run stops.
3. **Back:** Brobot 1, then Brobot 2, say his back line - "Yeah... Whoa, bro... I felt dizzy. Then, Bam!" -
   read from the Dizzy Brobots card (`battery_watch.back_lines`; `"say_from"` on their steps in `knobs.json`), so
   the card is the one place to change it.
4. **Brobots Ready:** the whole song - the wake, the arm lifts, the nods, "Brobots ready!" together.

## SECTION: REBOOT

## STEP cozmos_sing_0101

> TEXT:

## STEP cozmos_cubewave_0102

> TEXT:

## STEP brobots_reboot_0103

> TEXT:

## STEP host_say_0104

> TEXT:

## STEP brat_say_0104

> TEXT:

---

## SECTION: READY

## STEP song_0201

> TEXT:
