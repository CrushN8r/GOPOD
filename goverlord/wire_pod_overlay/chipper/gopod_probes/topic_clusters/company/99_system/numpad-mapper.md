# The numpad mapper
- **words:** numpad, numpad mapper, numpad map, keys, KP0, KP1, numlock, push to talk
- **ask:** Which key talks to whom?
- **chain:** Goverlord > KEYNOTE (Keys, the Butler) - his set of keys, the spine of who talks to whom: each key, both NumLock layers, to one persona and a body. The persona the key names is who answers - its name, card and brain; the body is only where it speaks.
- **see also:** keynote-vale.md (KEYS owns the map), the personas folder (each persona card), brobot-bubbles, chat-page-words
- **voices:** each key's voice is set in the chat page's Numpad voices panel, which saves it in 11_voices_and_weather.json (reporter_voices.hosts for every persona - the Brobots' page voices too, used when their robots can't speak) - it stays there so the panel keeps working.
- **the keys today:** on each persona's card (`- key: KP3`), like the robot it has (`- robot: Cozmo 1`) - change the line and the key is theirs. The fixed ones: * all the Brobots - / skip - 000 exit.
- **summary:** The numpad mapper: each key, NumLock on and off, to one persona and a body; the . key is any persona, the * key is the Brobots.
---
## The "." key - any persona: name who you ask; no name, the topic's owner answers (numpad_ptt.any)
1. label: ANY PERSONA
2. default_owner: Brobot 1
3. redirect_text: That's {owner}'s job - {owner}, over to you!

## The * key's name - the picker, the header and the key all say it (numpad_ptt)
1. all_label: Brobots

## The keyboard picker's words (numpad_ptt.picker)
1. all_first: {all} 1,2
2. all_second: {all} 2,1
3. unassigned: unassigned
4. on: `{n} Numlock ON: {persona}`
5. off: `{n} Numlock OFF: {persona}`
6. any: `. Any persona: name who you ask`

## The README's cast table (readme_cast)
1. head: `| Key | Who | What they do |`
2. rule: `|---|---|---|`
3. row: `| {key} | {who} | {what} |`
4. numlock_off: `{key}, NumLock off`
5. on_body: `{who}, on {body}`
6. on_location: `{who}, on location`
7. all_who: **All the Brobots**
8. all_what: One line, both answer.


## A key of one layout only
1. A key comes from the personas' cards, the same in both layouts. A layout that needs its own names it here: a "## ... (numpad_maps.pc.numlock_on.KP9)" section with persona, body and status.

## USB numpad - The map (numpad_maps.usb)
1. _note: Golden numpad/NumLock persona mapping - single source of truth: gopod_probes/topic_clusters/company/99_system/numpad-mapper.md.

## USB numpad - The fixed lanes - not part of the KP0-9 grid (numpad_maps.usb.fixed_lanes)
1. _note: Not part of the KP0-9 persona grid - always-on, independent of NumLock state. Two separate lanes on the same physical numpad, per operator: '000' and 'KP0' are NOT the same lane.

## USB numpad - Lane 000 - Exit (numpad_maps.usb.fixed_lanes.000)
1. action: Exit
2. gesture: 3x tap in quick succession
3. status: live

## USB numpad - Lane KP0 - the Butler (press/hold) - see numlock_on (numpad_maps.usb.fixed_lanes.KP0)
1. action: the Butler (press/hold) - see numlock_on.KP0; 3 quick taps still exit
2. gesture: press/hold
3. status: live
4. _was: Guest-mic chat participant (2nd operator / invited guest), decided_not_built

## USB numpad - Lane * - All Brobots - push-to-talk, in the order (numpad_maps.usb.fixed_lanes.*)
1. action: All Brobots - push-to-talk, in the order the All menu picks
2. gesture: press/hold
3. status: live

## USB numpad - Lane / - Skip (numpad_maps.usb.fixed_lanes./)
1. action: Skip
2. gesture: tap
3. status: live

## PC keyboard - The map (numpad_maps.pc)
1. _note: Golden numpad/NumLock persona mapping - the PC keyboard layout - a copy of the USB numpad layout, yours to change; gopod_probes/topic_clusters/company/99_system/numpad-mapper.md.

## PC keyboard - The fixed lanes - not part of the KP0-9 grid (numpad_maps.pc.fixed_lanes)
1. _note: Not part of the KP0-9 persona grid - always-on, independent of NumLock state. Two separate lanes on the same physical numpad, per operator: '000' and 'KP0' are NOT the same lane.

## PC keyboard - Lane 000 - Exit (numpad_maps.pc.fixed_lanes.000)
1. action: Exit
2. gesture: 3x tap in quick succession
3. status: live

## PC keyboard - Lane KP0 - the Butler (press/hold) - see numlock_on (numpad_maps.pc.fixed_lanes.KP0)
1. action: the Butler (press/hold) - see numlock_on.KP0; 3 quick taps still exit
2. gesture: press/hold
3. status: live
4. _was: Guest-mic chat participant (2nd operator / invited guest), decided_not_built

## PC keyboard - Lane * - All Brobots - push-to-talk, in the order (numpad_maps.pc.fixed_lanes.*)
1. action: All Brobots - push-to-talk, in the order the All menu picks
2. gesture: press/hold
3. status: live

## PC keyboard - Lane / - Skip (numpad_maps.pc.fixed_lanes./)
1. action: Skip
2. gesture: tap
3. status: live
