# Rapid Fire Beats

**Status:** WIP
- **summary:** Duo beatboxing: Brobot 1 keeps four on the floor (boom, boom, boom, boom), Brobot 2 lands "Bam!" on beats 2 and 4, with a swivel on the spot between.
- **folder:** drop-in

---

Duo beatboxing, the rapid fire way: two lines started at once, their own `" "` commas timing the
gaps. Brobot 1 keeps four on the floor, a bass drum "boom" on every beat; Brobot 2 rests on 1 and 3
and lands "Bam!" on beats 2 and 4. Units, as rapid fire's: each piece about 0.5 s, so a bar of four
beats is about 2 s. Between the two rounds both Brobots swivel on the spot, out and back.
A first draft, to tune live: one `" "` more or fewer in Brobot 2's line moves every Bam.
Play it: `system-play brobots_rapid_fire_beats` in the Brobots chat (add `dry` to try it without
the robots).

---

## SECTION: OPENING

## STEP brobots_wake_0101

---

## SECTION: BEAT ONE

## STEP host_say_0201
> TEXT: boom,boom,boom,boom,boom,boom,boom,boom.

## STEP brat_say_0201
> TEXT: " ",Bam!," ",Bam!," ",Bam!," ",Bam!.

---

## SECTION: SWIVEL

## STEP host_swivel_0301

## STEP brat_swivel_0302

## STEP host_swivel_0303

## STEP brat_swivel_0304

---

## SECTION: BEAT TWO

## STEP host_say_0401
> TEXT: boom,boom,boom,boom,boom,boom,boom,boom.

## STEP brat_say_0401
> TEXT: " ",Bam!," ",Bam!," ",Bam!," ",Bam!.

---

## SECTION: CLOSING

## STEP brobots_exit_0501
