# GOPOD system help
- **words:** system-help, help, commands, system commands
- **ask:** What system- commands are there?
- **see also:** system-texts (what each command answers)
- **summary:** The system- commands: set, add, remove, lingo and the rest, each in one line.
---

## The help list, in order (system_help.lines)
1. system commands (typed on this keyboard):
2.   system-set <setting> <value>      change a setting (system-set master-volume 35%)
3.   system-set <path.to.setting> <value>   any setting by its path (system-set managers.qr_note Scan it!)
4.   system-add / system-remove <path> <item>   an item in a list, or key = value in a group
5.   system-lingo <brobots|reporters|butler> <word> = <said>   (remove <word>; the lingo alone: its list)
6.   system-lingo-improver             the lingo improver page: pick a voice, hear a spelling, keep it
7.   system-topic [<topic> ...]        a chapter topic: words, points (say lines), label, reminder, pictures
8.   system-skip                       skip the voiced lines playing - in the tour, on to the next scripture (from Voices ready on)
9.   Esc                               exit the run going (a song, the tour); with none, skip
10.   system-restart                    a forced restart, like wpr 2 (speaker + mic set); the page reloads itself
11.   system-audit                      the full audit, no robots called: files, Go tests, web page, phone app, every test, the log
12.   system-score <song>               a song's score: every step and its words
13.   system-start [song]              a run (system-start bingo-test); alone, the runs it starts
14.   system-stop-runs                 stops whatever is going: a run at its next safe spot, the tour, a chat turn
15.   system-play <song> [from <step>] [to <step>] [robot 1|2] [dry]   a song or part of it (pha0b)
16.   system-gap <seconds>|off|default  reporter gap for system-play
17.   system-tweaks on|off              apply phcal tweaks before a live system-play
18.   system-calibrate <move> <1|2> [values] [dry]   one move alone (phcal)
19.   system-set <song> tempo <seconds>   the song's tempo (tempo-set); a step's tempo_factor too
20.   system-brobot <stats|volume|eyes|locale|units|location|timezone|say|wake|head|lift|wheels|camera> [1|2|both]   (system-robot works too)
21.   system-faces [list|rename|delete|add] [1|2]   the faces a Brobot knows
22.   system-value-points [lock|<topic>]   the golden value points: locked? changed? a topic's; lock on purpose
23.   system-anim <text> [1|2|both]     the animationWI tester: {{playAnimationWI||angry}} and words, through Wire-Pod's say route
24.   system-usb                        Git Repo's panel: the USB ports (live in the menu), and the weather RUN mapped to its API
25.   system-alias [<name> [args]]      the terminal's aliases from their cards; ✓ ones run here
26.   system-voices                     numpad voices: KPN > persona [voice] (change them in the menu)
27.   system-voices-report [3d|week|month|year]  most asked questions, the ones with no card, and voice files: made, played, most played (report only)
28.   system-tpu [restart]              the Edge TPU worker's state, or start it again
29.   system-photos [1|2]               a Brobot's photos
30.   system-cams [tpu]                 the Brobots' cameras and the webcam side by side; tpu = the Edge TPU on the selected one
31.   system-chats <words> [operator|brobots|managers]   search every saved session's chat
32.   system-chat-save [session]        a readable chat.md in the session's folder
33.   system-menu-theme <preset>        the menu's look: dark, light, blue, green, purple
34.   system-visual [next|prev|<id>]    the TPU +/- rotation: a feed's frame and its Edge TPU objects (KP+ / KP-)
35.   system-version                    Wire-Pod's commit, the newest, what an update touches
36.   system-native [on|off]            Wire-Pod's own voice answers (was the Native? box)
37.   system-numpad on|off              the numpad keys as push-to-talk (was the Numpad? box)
38.   system-numpad-layout [usb|pc]     the numpad's key layout - USB numpad or PC keyboard (then F5)
39.   system-set <song> <step> <field> <value>   change one step (volume, text, timing)
40.   system-set <song> [step]          a song's steps, or one step
41.   system-set-list                   every setting, song and step field
42.   system-locate <thing>             where it lives, file:line (a setting, a song step, a word)
43.   system-locate-list                every setting's and song's file:line
44.   system-undo                       put back the last system-set
45.   system-status                     Wire-Pod, language model, page, run, Brobots' battery
46.   system-find <word>                where a word shows up: the log (6 hours), settings, songs
47.   system-search <words>             GOPOD's own web search, the results (to the Brobots: "search <words>")
48.   system-office-building            the GOPOD office buildings page: each part of GOPOD as an office tower
49.   system-check                      every file the settings, chapters and songs name - all there?
50.   system-voices-rebuild [go]        check, back up every voice, then wpr 2 + F5 makes them all again
51.   system-test-list                  the tests: system-test-<name>, several in a row, system-test-all (the audit)
52.   system-test-game                  every topic, value point and Easter egg found by its own words (no robots, no model)
53.   system-record on|off              Record Session on or off (the page's Record? box)
54.   system-brain                      the brain chain: every answer's record (who asked, who answered, the line, its kind), and the session so far
55.   system-robots-off on|off          robots off: nothing reaches the Brobots; their says play on the page in their numpad voices, says and animations captured for a replay
56.   system-run-check off|on|replay    run check: off = sound off (robots off, page muted, the chat drawn as ever); on = sound back, its chat lines saved; replay plays them at normal volume
57.   system-docbs [<pool> [add|remove <line>]]   DocBS's lines - the pools, one pool's lines, or add / remove one
58.   system-tour                       the system window tour: Goverlord goes through the Scrolls, scripture by scripture; safe commandments run (again: stop)
59.   system-scrolls                      the GOPOD System Scrolls (GOPOD_SYSTEM_SCROLLS.md, the system's master reference) written again from the system as it is now
60.   system-test-admin-run             the 100% admin run self-check: every line in order - points not revealed, eggs not found, prizes not given, dry reminders
61.   system-test-replay                the chat page plays every egg kind, both prizes and the Operator voices (no robots)
62.   system-reload                     the cards read again now - a card change is live without a restart
63.   system-help                       this list
