# Fart Joke

**Status:** WIP
- **summary:** Brobot 2 sets up an elevator, three thinking pauses (the golden thinking please wait: arm lift, nod, "Thinking, please wait." spoken with no bubble, searching) end in a fart each (`fart sfx/`, at 80%), Brobot 1 goes frustrated, then angry, then leaves.
- **folder:** drop-in

---

Brobot 2 sets up an elevator, three thinking pauses (the golden thinking please wait: arm lift, nod, "Thinking, please wait." spoken with no bubble, searching) end in a fart each (`fart sfx/`, at 80%), Brobot 1
goes frustrated, then angry, then leaves. `system-start fart-joke` to KEYS. Goverlord says
"Fart joke started." and "Fart joke complete." (the session's run lines).

---

## SECTION: OPENING

## STEP brobots_wake_0101

---

## SECTION: ELEVATOR

## STEP brat_say_0201
> TEXT: Hey bro, pretend you and I are stuck in an elevator.

## STEP host_thinking_0202
## STEP host_say_0202
> TEXT: Ok. Done.

## STEP brat_say_0204
> TEXT: Listen closely to the forcible expulsion of gaseous waste!
## STEP brat_fart2_0204

## STEP host_beat_frustrated_0205
## STEP host_say_0205
> TEXT: Bro! Nasty particulates!

## STEP brat_say_0206
> TEXT: Wait! Firing!
## STEP brat_fart1_0206

## STEP host_beat_angry_0207
## STEP host_say_0207
> TEXT: Bro! Brobot 1 has left the elevator.

## STEP brat_say_0208
> TEXT: Wait! One more!
## STEP brat_fart3_0208

## STEP spot3_firetruck_0209
## STEP spot4_firetruck_0209
## STEP host_danger_0209
## STEP host_beat_angry_0209
## STEP host_say_0209
> TEXT: Bro!

---

## SECTION: CLOSING

## STEP brobots_exit_0301

