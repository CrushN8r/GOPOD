# songs

- **summary:** Each folder here is one song: `story.md` (its lines) and `knobs.json` (what each step does, and when).
- **folder:** required

---

Each folder here is one song: `story.md` (its lines) and `knobs.json` (what each step does, and
when). The folders are the list.

This folder is the anchor: cards outside it link here, never to a song inside it, so a song
folder can be dropped in or pulled out without editing anything else.

- `_new_song/` - the template: copy it to start a song (`_new_song/_llm_warm/` for an LLM warm
  song). what every song must have: `song-schema.md`, in the Ops manual
  (`company/ops_manual/schemas/`).
- `global_knobs.json` - the move values and waits every song starts from; a song's own
  `knobs.json` overrides them, a step's own value over that.
- `tools/` - the song engine and its helpers.
- How a song is made, played and edited: [song making](../../../docs/alias_play_studio/02_SONGS.md).

Not in the repo: `zKnobs.json`, `runs/`, `notation/` (each song's private working files).

<details><summary>Game card: our songs</summary>
<!-- gopod topic: 02_the_songs -->

# our songs
- **chapter:** Show and tell

- **words:** songs, song, your routines, what shows, your shows, performances, scripted, sequences
- **reminder:** Hey, that reminds me... We perform songs too - the Bingo test, the nap, the fart joke.
- **say 1:** The Bingo test: the two of us trade banter and call three Bingo balls - B-1, I-9 and O-0.
- **notes 1:** the Bingo test | two Brobots, three Bingo balls | B-1, I-9, O-0 | "system-start bingo-test"
- **notes 2:** the nap | "Do Baby Robots Dream?" | we sleep through the narrated poem | wake up together
- **notes 3:** the fart joke | stuck in an elevator | three thinking pauses, three farts | "system-start fart-joke"
- **ask:** Tell me about your songs
- **summary:** the Bingo test: two Brobots, three Bingo balls | the nap: we sleep through the narrated poem, wake up together | the fart joke: an elevator, three farts
- **source:** goverlord/runtime/songs/README.md
- **ask 1:** Brobot 2, what songs do you do?
- **ask 2:** Brobot 1, and the song where you two fall asleep?
- **ask 3:** Brobot 2, what's the song in the elevator?

---

Your songs - scored sequences you perform together, typed in the chat to start ("system-start bingo-test", "system-start baby-brobots", "system-start fart-joke"):
1. The Bingo test: the two of you trade banter and call three Bingo balls - B-1, I-9 and O-0 - a test before the real Bingo game.
2. The nap, "Do Baby Robots Dream?": a lyric video - you both sleep through a narrated poem with music, then wake up together.
3. The fart joke: Brobot 2 sets up an elevator, three thinking pauses each end in a fart, and Brobot 1 gets frustrated, then angry, then leaves.

</details>

## Folders
1. [song tools](tools/README.md)

Every song is a drop-in: found from what is in this folder, not listed here - the Ops manual's drop-in folders rule ([Game rules](../../wire_pod_overlay/chipper/gopod_probes/topic_clusters/company/ops_manual/game_rules/README.md)).
