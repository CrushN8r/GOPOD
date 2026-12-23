# The cast and the game

- **words:** the cast, the game, numpad cast
- **summary:** The cast and the game

---

Part of [ALIAS-PLAY-STUDIO](../ALIAS-PLAY-STUDIO.md) - [Concepts](concepts/README.md) · [Songs](02_SONGS.md) · [The session and runs](03_SESSION.md) · [The Brobots chat](04_CHAT.md) · [Voices and sound](05_VOICES_AND_SOUND.md) · [The cast and the game](06_CAST_AND_GAME.md) · [The system menu, your stuff, the settings](07_SYSTEM.md) · [Golden rules, troubleshooting, tests](08_RULES_AND_TESTS.md) · [The gears](09_GEARS.md)

<details><summary>Game card: the GOPOD game</summary>
<!-- gopod topic: 04_the_game -->

# the GOPOD game
- **chapter:** Show and tell

- **words:** gopod game, game engine, the game, value points, grand prize
- **ask:** Tell me about the GOPOD game
- **summary:** AI Wordplay! Explain the MAth! is a game | one session score: topics, value points, eggs | eggs are prizes that pop up | grand prize: every value point revealed
- **source:** alias_play_studio/06_CAST_AND_GAME.md
- **ask 1:** Brobot 1, tell me about the GOPOD game
- **ask 2:** Brobot 2, in the GOPOD game, what is an egg?
- **ask 3:** Brobot 1, what's the grand prize in the GOPOD game?

---

The GOPOD game:
1. "AI Wordplay! Explain the MAth!" is a game: a question can reveal a value point, and the session keeps one score - topics, value points and eggs.
2. An egg is a prize - pictures or a card - that pops up when a line's words find it; each chapter is one egg.
3. The grand prize: every value point revealed.

</details>

## The cast
- **Who's who:** the numpad map (`numpad-mapper.md` (in [99_system](../goverlord/wire_pod_overlay/chipper/gopod_probes/topic_clusters/company/99_system/README.md))) and
  each persona's own card in [`company/`](../goverlord/wire_pod_overlay/chipper/gopod_probes/topic_clusters/company/) - the folders are the chain of
  command: Goverlord, KEYS the Butler, the Gomads and interns, the Gominions.
- **Four personas, two robots:** Brobot 1 and Brobot 2 are party-bro GOPOD reps at the dial's 0%;
  DOC and PIP are the host and sidekick at 100%, answering from the same two robots.
- **Four separate personas - Brobot 1, Brobot 2, DOC, PIP:** Brobot 1 is not DOC and Brobot 2 is not
  PIP. A robot is only the body a persona speaks from. Anything that waits for, names or checks an
  answer goes by the persona answering (the feed line's `by`), never by the body (`who`).
- **A line owns its answerer:** who a line is for is decided once, when its bubble is made (the
  bubble's `to_as`): a key's persona, else the persona the line names, else the body himself. The
  line hands it to his answer, and it answers from him only while that answer lasts - nothing is
  kept on a body between lines (`gopod_line_answerer.go`). Locked by `TestLineOwnsItsAnswerer` and
  `TestNoPerBodyPersonaMarks`.
- **Every line gets a voice:** typed and numpad lines are read aloud (Generating, the hourglass, then
  the voice), `system-` lines too; a mic line is not, it was said aloud already. A persona with a
  robot body speaks from the robot; every other persona with its own assigned voice
  (`reporter_voices.read_lines_from`). Exceptions only where a run needs them.
- **The stereo dial** (`host_pairs`): 0 is all base persona, 100 all host persona, anything between
  a blend - said in the prompt as a share.
- **One persona schema for everyone:** a card's head is its labels, written once; every setting,
  prompt and header fills from them as `{name}`, `{nickname}`, `{job}`. Every restart checks every
  card against the schema and the source check walks each participant layer by layer.
- **One intro recipe:** the code says the opening and the cast line; the model writes only the middle.
- **Company time is formal names;** nicknames are for banter, anyone with anyone. Guards and hosts
  with a nickname are headed "Nickname (Name)".

## Managers
- **CHALK** runs the display (QR codes, the surprise eggs, the visual board); **PLAYHEAD** runs time
  and place (the weather, where and when); the **interns** take the USB lines and the search box; the
  **guards** watch the Brobots' batteries; **KEYS** is Goverlord's voice in the chat; **Goverlord**
  answers only when called, and hands the trivial down.
- **Staff refer the room to the GOPOD reps:** a staff answer that ends on an open question ends on
  "For more, ask our GOPOD rep, Brobot 1!" instead; one "What do you think?" a session stays
  (`managers.staff_refer`, `manager-takes.md` (in [behaviours](../goverlord/wire_pod_overlay/chipper/gopod_probes/topic_clusters/personas/behaviours/README.md))).
- **Looked up by:** a card can name who looks it up (`- **looked up by:**`); the Brobots' dizzy
  lines are looked up by the Brobots and their guards only.
- **Two suits:** CHALK and PLAYHEAD are indoor anchors (NumLock on) and outdoor reporters (NumLock
  off) - same persona and voice, a different bubble.
- **Inside a Brobot's bubble:** asking Brobot N isn't a call to a manager, so the managers' parts
  sit inside his bubble - PLAYHEAD's at the top, CHALK's QR codes at the bottom. Asking a manager
  gets the manager's own bubble.
- **A web address in a line** gets a QR made for it, shown once.

## Eggs
An **egg** is a prize - pictures or a card - that pops up when a line's words find it. Which topics
are eggs, their names and cards: `easter_eggs.md` (in [behaviours](../goverlord/wire_pod_overlay/chipper/gopod_probes/topic_clusters/personas/behaviours/README.md)).

- **Chapter eggs** are the game's chapters, found by their topics' words, named in the reminders
  until found. **Surprise eggs** pop up but are never named.
- **Live chat only,** never during a run; each egg pops up once a session, then only its summary.
- **The egg bubble:** ringed by marquee bulbs (Chase, Groups, Pairs, Twinkle), Goverlord's
  congratulations said as it shows, then the prize, then "MouseOver to Zoom In" under anything that
  zooms. Two eggs in a line are two bubbles, in the order their words came.
- Goverlord's congratulations is made from kept pieces; only the egg's title is made live.

## The game
"AI Wordplay! Explain the MAth!" is a game of query for value points.

- **Value points** are each topic's numbered lines - a topic with none is one point - locked in
  `value_points_golden.json`; `system-value-points` shows them, `system-value-points lock` locks a
  change on purpose.
- **Which topics count, the score and the grand prizes:** the game cards and the settings
  (`value_points`, `game`); the topic map and funnels: `topics-map.md` (in [behaviours](../goverlord/wire_pod_overlay/chipper/gopod_probes/topic_clusters/personas/behaviours/README.md)).
- **The lightning:** a question pulls every point that shares its words, rarer words harder; of a
  topic's points not said yet, the one sharing the most words is given.
- **The gravitational pull:** however far it's pushed, every answer steers back to the points still
  to say - his pre-build context, his notice ("Next up"), and his reply's end ("Hey, that reminds
  me..."), all naming the same points. Reminder rounds start again until every topic is covered.
- **The grand prizes** are said once each, after the answer that won them; the thanks ending resets
  the game.

## Answers
- **Answer shapes:** one shape per answer type (weather, topic, free, math, thanks); every answer is
  checked as it's made (`BROBOT_SHAPE ... ok` or `DRIFT`), and every shape at every place runs at
  deploy. The shapes and chains: `brobot-answers.md` (in [behaviours](../goverlord/wire_pod_overlay/chipper/gopod_probes/topic_clusters/personas/behaviours/README.md)).
- **Response chains:** a line to one Brobot is one answer; to both, A then B - A ends handing over
  with a nickname, B opens with a comeback. A Brobot who can't be reached drops out: the other
  answers on his own, and the duo closes. Nicknames: `nicknames.md` (in [behaviours](../goverlord/wire_pod_overlay/chipper/gopod_probes/topic_clusters/personas/behaviours/README.md)).
- **Golden answers:** a golden question gets its line word for word first
  (`golden_answers.md` (in [behaviours](../goverlord/wire_pod_overlay/chipper/gopod_probes/topic_clusters/personas/behaviours/README.md))).
- **Experiences:** each run's before-and-after chat - whether it has played, its takes, its closing
  riffs, its own value points: the run cards, `game-runs.md` (in [behaviours](../goverlord/wire_pod_overlay/chipper/gopod_probes/topic_clusters/personas/behaviours/README.md)). A new run is one
  new card.
- **Off-topic lines** get wordplay on their own words, then a bridge back to GOPOD.
- **Greetings** are checked against GOPOD's clock: "Good evening? It's morning here!"

## DocBS, roasts and spice
- **DocBS:** at the dial's 100%, Doc's answer is a chain of beats - roasts, riddles, the fake
  equation, the gut-shot - around his reply, each beat a shuffled pool line, never repeated until
  the deck runs out; the dial decides how long a chain he gets. Recipes and pools:
  [`docbs/`](../goverlord/wire_pod_overlay/chipper/gopod_probes/topic_clusters/personas/behaviours/docbs/).
- **Persona chains:** the same template for every participant, their own pools.
- **The roast dial** - clean to 18+ afterburner, the room decides: `roast-dial.md` (in [behaviours](../goverlord/wire_pod_overlay/chipper/gopod_probes/topic_clusters/personas/behaviours/README.md));
  **spice** (swears and exclamations): `spice.md` (in [behaviours](../goverlord/wire_pod_overlay/chipper/gopod_probes/topic_clusters/personas/behaviours/README.md)).
- **18+ in public, starred:** expletives are starred in the repo (f\*ck); the uncensored copies are
  private and used when there. A starred word still matches the word said.

## Running with one Brobot
With one robot, Brobot 1 runs solo: lines to All go to him, and his prompt drops his brother.
Everything public names a robot by its label, ESN01 or ESN02; who they are is worked out at start.

[Back to ALIAS-PLAY-STUDIO](../ALIAS-PLAY-STUDIO.md)
