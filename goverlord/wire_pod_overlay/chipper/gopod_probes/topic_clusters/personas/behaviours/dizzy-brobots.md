# Dizzy Brobots
- **words:** dizzy, battery, low battery, freeze, reboot
- **ask:** What do the Brobots say when their battery runs low?
- **looked up by:** Brobot 1, Brobot 2, DOC, PIP, INTEL 404 PNFH, INTEL 404 PNFT
- **see also:** nicknames (the comeback's {title} {nickname}), weather_run (the same hand-over), math-aftermath-news-channel.md (the guards)
- **summary:** The Brobots' dizzy lines: said before a freeze, reboot or battery drain, a call for help getting home when off the charger, and a line when he's back. The Cozmos too: the intern's dizzy line when his Cozmo runs low, and his Cozmo's security guard when its eyes are gone and when they're back. The Scouts: each guard watches the other's Scout - not detected, and back.
---

## Before a freeze, reboot or battery drain: his dizzy line (battery_watch.lines)
1. Brobot 1: Whoa, bro... I'm feeling dizzy. |
2. Brobot 2: Bro, I'm feeling dizzy... |
3. GIT REPO: I'm feeling dizzy... |
4. CACHE PYC: I'm feeling dizzy... |

## Said after it only when he's off the charger, then he heads to his charger himself (battery_watch.home_lines)
1. Brobot 1: I need help getting home.
2. Brobot 2: can someone help me get home?
3. GIT REPO: My Cozmo needs its charger.
4. CACHE PYC: My Cozmo needs its charger.

## After a freeze, reboot or battery drain: back, his line (battery_watch.back_lines)
1. Brobot 1: Yeah... Whoa, bro... I felt dizzy. Then, Bam!
2. Brobot 2: Yeah... Whoa, bro... I felt dizzy. Then, Bam!

## A Cozmo's eyes: its intern's dizzy line comes before they go; gone, its security guard says which one and what to do (battery_watch)
1. cozmo_low_volts: 3.6
2. cozmo_down: Security alert: {cozmo}, {intern}, dropped off. Eyes gone. Lift its arm, then robots-cozmos capture.
3. cozmo_released: Security alert: {cozmo}, {intern}, has been released too long. Lift its arm, then robots-cozmos capture.
4. cozmo_released_minutes: 20

## His robot didn't answer an answer's control request in time: a silent note in his bubble (robots_off)
1. down_title: Network error
2. down_note: {brobot}'s robot didn't answer - his words post here, in his page voice.

## "Are you (feeling) dizzy?", "How's your power level?", "How you doin'?" - the check-up, everyone asked (battery_watch)
1. ask_words: are you dizzy | are you feeling dizzy | how's your power level | how is your power level | what's your power level | how you doin | how you doing
2. ask_line: My power level is {volts} volts. {state}
3. ask_note: You were asked how you are. Your power level is said for you at the start of your answer - you are {state}. React to it your own way, in your own voice; never repeat the number.
4. ask_note_guard: You were asked if your Brobot is dizzy. Your security report is said for you first: {report} React to it in your own voice, one short line; never repeat the number.
5. ask_note_others: You were asked if a Brobot is dizzy. The Brobots' batteries are the guards' job: {guards}. Say so your own way, and hand it to them.

## How he is, asked (battery_watch.ask_states)
1. good: I'm good, bro!
2. full: Resting full on my charger, bro!
3. missing: My power level isn't read yet, bro.
4. cozmo_missing: My Cozmo isn't connected. Lift its arm, then robots-cozmos capture.
