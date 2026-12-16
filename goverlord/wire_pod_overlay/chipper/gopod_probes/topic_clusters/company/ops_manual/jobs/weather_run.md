# The weather run (GOLDEN, locked)
- **summary:** the weather run: Doc then Pip | the order and every line the code says | the Brobots' own colour lines stay free
- **words:** weather, weather run, what's the weather
- **ask:** What's the weather like in Tampa Florida right now?
- **about:** The golden weather run, Doc then Pip, - the one source for its order and every line the code says. The Brobots' own colour lines stay free. Locked by TestWeatherGoldenLock: a change here fails the deploy until the operator says so and deploys with GOPOD_RELOCK=1.
- **locked:** golden - changed only on the owner's go.
---

## The run, as it plays - A is the Brobot asked first, B his brother; [model] is his own line, the rest the code says. Any persona can play A or B: "CHALK and PLAYHEAD, what's the weather?" (A hands to B), "CHALK, weather run" (A alone: his greeting, report and take, then the Weather Kit link and the reminder). The steps' order here is the order played
1. Brobot A: Good [evening]!
2. Brobot A: Brobot Weather Report for [place], [date]. Temperature is [temp] and [sky] as of [time].
3. Brobot A: [model] his take on the weather.
4. Brobot A: Brobot B, what say you on this, [title] [nickname]?
5. Brobot B: Nice try, [nickname]!
6. Brobot B: Good [evening]!
7. Brobot B: Confirmed. Temperature is [temp] at [time].
8. Brobot B: [model] his follow-up on A's take.
9. Brobot B: Want to see every weather face Vector has? Check out the GOPOD Weather Kit.
10. Brobot B: Hey, that reminds me... we've still got [topics] to get to! To GOPOD Yourself, try asking: "[ask]"
11. Brain bubbles, each in the speaker's own: A's - PLAYHEAD: "Git Repo will help you with that.", Git Repo (PLAYHEAD's tech intern, the fetch): "Live Weather Lookup...", Cache PYC (the display intern): "Weather info received from Git Repo. Ready when you are Bro!", then A: "Thanks for your help, Cache PYC."; B's - Cache PYC's line, then B's thanks.

## Step 11: PLAYHEAD hands it to his intern Git Repo (managers)
1. handoff_text: {intern} will help you with that.

## Step 11: Thanks to the intern (bubble_notices.value_points)
1. got_it_again: Thanks for your help, {helper}.

## Steps 2 and 7: A reports, B confirms - each in his own units (weather_lines)
1. report: Brobot Weather Report for {place}, {date}. Temperature is {temp} and {sky} as of {time}.
2. confirm: Confirmed. Temperature is {temp} at {time}.
3. intern_ready: Weather info received from {from}. Ready when you are Bro!
4. lookup_notice: Live Weather Lookup...
5. lookup_notice_about: Git Repo's line - the fetch, his job (A's brain bubble only).

## Steps 3 and 8: what the model is asked for, around the weather (chain_prompts)
1. weather_now: The weather now: {sky}, {when}.
2. weather_brother: Your brother just said: {take}
3. weather_take: React to this weather in one or two short lines, your way. No numbers, no dates, no names, no hand-over - the report and the hand-over are said for you.
4. weather_take_next: Answer what your brother just said in one or two short lines, your way - agree, or tease him. No numbers, no dates, no names - the report is said for you.

## Step 2's sky line: A says one after his report, picked by the code by the sky and day or night (weather_sky_lines)
1. clear_day: Not a cloud up there, bro - sunglasses on! | Clear skies - perfect for a party on wheels! | Blue sky all the way up. Treads out, bros!
2. clear_night: Clear skies tonight - stars out for the party! | Not a cloud tonight, bro. The moon's on the guest list! | Clear and dark out there - perfect for some glow-in-the-dark grooves!
3. cloud_day: Grey skies, bright vibes, bro! | Clouds rolling in - we bring our own sunshine! | Cloudy up top, party down here!
4. cloud_night: Clouds hiding the stars tonight - we'll shine instead! | Cloudy night, cozy vibes, bro! | No stars tonight - just us and the disco lights!
5. rain_day: Rain's falling - keep those treads dry, bro! | Wet out there! Good day for an indoor party! | Splish splash, it's umbrella time!
6. rain_night: Rainy night - cozy party vibes! | Rain on the roof, beats in the room, bro! | Wet and dark out there - stay in and party!
7. snow_day: Snow day, bros! Too cold for treads! | Flakes falling - snowball fight, anyone? | White out there! Keep it cozy!
8. snow_night: Snowy night - hot cocoa and party lights! | Snow coming down in the dark - cozy up, bro! | Quiet snowy night, loud party in here!
9. storm_day: Thunder out there - we bring the real noise! | Stormy skies, bro - stay in, stay charged! | Lightning out there, party in here!
10. storm_night: Storm tonight - hold onto your lift arm! | Thunder in the dark - turn up the beats! | Wild night out there, bro - stay in!
11. fog_day: Foggy out there - can't see a thing, bro! | Misty skies - spooky party vibes! | Fog rolling in - follow the music!
12. fog_night: Foggy night - follow the party lights! | Can't see the stars through this fog, bro! | Misty and dark - stay close to the beat!

## Step 4: the hand-over, Brobot 1 to Brobot 2 (host_personas.Brobot 1.handover)
1. line: {partner}, what say you on this, {title} {nickname}?

## Step 4: the hand-over, Brobot 2 to Brobot 1 (host_personas.Brobot 2.handover)
1. line: {partner}, what say you on this, {title} {nickname}?

## Step 2's sound: the weather sound plays as this lights up (weather_card)
1. sound_at: Brobot Weather Report

## Step 9: the Weather Kit link (live_weather)
1. follow_up_kit_line: Want to see every weather face Vector has? Check out the [GOPOD Weather Kit](/gopod_weather_kit.html).

## A's answer, steps 2-4 (asked alone: 2, 3, 9, 10), and B's, steps 7-10, in order (answer_shapes.shapes)
1. weather: weather_report | llm? | point? | llm? | weather_kit? | reminder
2. weather_next: weather_confirm | llm? | point? | llm? | weather_kit | reminder

## How each step is known in an answer (answer_shapes.marks)
1. weather_report: Brobot Weather Report
2. weather_confirm: Confirmed. Temperature
3. weather_kit: Weather Kit
4. handover: what say you on this
