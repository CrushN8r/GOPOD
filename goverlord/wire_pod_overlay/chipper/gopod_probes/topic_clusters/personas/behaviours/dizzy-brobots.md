# Dizzy Brobots
- **words:** dizzy, battery, low battery, freeze, reboot
- **ask:** What do the Brobots say when their battery runs low?
- **looked up by:** Brobot 1, Brobot 2, DOC, PIP, INTEL 404 PNFH, INTEL 404 PNFT
- **see also:** nicknames (the comeback's {title} {nickname}), weather_run (the same hand-over), math-aftermath-news-channel.md (the guards)
- **summary:** The Brobots' dizzy lines: said before a freeze, reboot or battery drain, a call for help getting home when off the charger, and a line when he's back.
---

## Before a freeze, reboot or battery drain: his dizzy line (battery_watch.lines)
1. Brobot 1: Whoa, bro... I'm feeling dizzy. |
2. Brobot 2: Bro, I'm feeling dizzy... |

## Said after it only when he's off the charger (battery_watch.home_lines)
1. Brobot 1: I need help getting home.
2. Brobot 2: can someone help me get home?

## After a freeze, reboot or battery drain: back, his line (battery_watch.back_lines)
1. Brobot 1: Yeah... Whoa, bro... I felt dizzy. Then, Bam!
2. Brobot 2: Yeah... Whoa, bro... I felt dizzy. Then, Bam!

## His robot didn't answer an answer's control request in time: a silent note in his bubble (robots_off)
1. down_title: Network error
2. down_note: {brobot}'s robot didn't answer - his words post here, in his page voice.

## "Are you (feeling) dizzy?" - the catchphrase, everyone asked (battery_watch)
1. ask_words: are you dizzy | are you feeling dizzy
2. ask_line: My power level is {volts} volts. {state}
3. ask_note: You were asked if you're dizzy. Your power level is said for you at the start of your answer - you are {state}. React to it your own way, in your own voice; never repeat the number.
4. ask_note_guard: You were asked if your Brobot is dizzy. Your security report is said for you first: {report} React to it in your own voice, one short line; never repeat the number.
5. ask_note_others: You were asked if a Brobot is dizzy. The Brobots' batteries are the guards' job: {guards}. Say so your own way, and hand it to them.

## How he is, asked (battery_watch.ask_states)
1. good: I'm good, bro!
2. full: Resting full on my charger, bro!
3. missing: My power level isn't read yet, bro.

## His guard's warning and his answer (battery_watch)
1. guard_warning: Security warning: {brobot} is low, {volts} volts.
2. guard_handover: {brobot}, what say you on this, {title} {nickname}?
3. reply: Yeah... {line}

## Before every run: the guards' security sweep (battery_watch)
1. sweep_clear: Security sweep {n}: {brobot} detected, {volts} volts. Clear to proceed.
2. sweep_missing: Security sweep {n}: {brobot} not detected. Run on hold.
3. sweep_low: Security sweep {n}: {brobot} is low, {volts} volts. Not enough power to proceed.
4. sweep_full: Security sweep {n}: {brobot} at {volts} volts, resting full on his charger - a full Brobot reads about 3.6 volts there and stops charging. Clear to proceed.
5. sweep_stop: Thank you, security. {who} can't go on yet, so I'm stopping the run. Charge up, then start it again.

## Not detected: his guard switches him to his page voice, and back (battery_watch)
1. guard_down: Security alert: {brobot} not detected. Switching him to his page voice.
2. guard_back: Security: {brobot} detected. His own voice is back.

## The guards' folder check, with each battery reading: new cards are played at once (battery_watch)
1. folder_new: Security: {cards} new card(s) found in {folder}. They're in the game now.
2. folder_gap: Security: {card} has a format gap - {gap}. It plays, but please fix it.

## Off the network: the key to reach his robot (battery_watch)
1. ssh_key: ~/.ssh/vector_unlock/ssh_root_key
