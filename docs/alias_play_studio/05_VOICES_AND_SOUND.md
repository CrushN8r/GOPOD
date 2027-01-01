# Voices and sound

- **words:** voices, sound, sound effects
- **summary:** Voices and sound

---

Part of [ALIAS-PLAY-STUDIO](../ALIAS-PLAY-STUDIO.md) - [Concepts](concepts/README.md) · [Songs](02_SONGS.md) · [The session and runs](03_SESSION.md) · [The Brobots chat](04_CHAT.md) · [Voices and sound](05_VOICES_AND_SOUND.md) · [The cast and the game](06_CAST_AND_GAME.md) · [The system menu, your stuff, the settings](07_SYSTEM.md) · [Golden rules, troubleshooting, tests](08_RULES_AND_TESTS.md) · [The gears](09_GEARS.md)

<details><summary>Game card: voices and sound</summary>
<!-- gopod topic: 10_voices_and_sound -->

# voices and sound
- **chapter:** Show and tell

- **words:** voices and sound, the voices, who speaks, master volume
- **ask:** Tell me about the voices and sound
- **summary:** each persona its own voice | one master volume | speech 0.4 s after an animation
- **source:** docs/alias_play_studio/05_VOICES_AND_SOUND.md
- **ask 1:** Brobot 2, tell me about the voices and sound
- **ask 2:** Brobot 1, is there one master volume for every sound?
- **ask 3:** Brobot 2, voices and sound - how soon does speech start after an animation?

---

Voices and sound:
1. Each persona speaks with its own voice; a host's robot voice effects sit on top of its pitch.
2. One master volume: every sound the chat page plays - voices, the djent, the sting, songs, weather - plays at it.
3. Speech starts 0.4 s after an animation.

</details>

## Who speaks with which voice
- Each persona's voice, pitch and robot effect: the settings, `11_voices_and_weather.json` (in [gopod_settings](../../goverlord/wire_pod_overlay/chipper/webroot/gopod_settings/README.md))
  (`reporter_voices.hosts`, `voice_tweaks`, `robot_fx_presets`); which key reaches which persona:
  the numpad map.
- The Brobots speak with Vector's own voice, on the robots. Every other voice is made by Kokoro on
  this machine and played by the chat page, one after another.
- A robot effect runs on a copy of the voice and keeps its length, so the word times still fit.

## Voice files: made once, played many times
- At each Wire-Pod start every scripted line is made once, in the voice that says it, and kept,
  named by its voice and speed - a new voice never overwrites.
- Scripted and system voices are made once and kept for good (keep days 0). A live voice stays
  only while it's in use: at every start, one played fewer than `live_min_plays` (2) times in the
  last `live_keep_days` (3) days is deleted.
- `system-voices-rebuild` checks every file first, then sets every voice aside for a fresh make at
  the next `wpr 2`.
- A numpad line plays the mic's own recording, evened and timed like a made voice.
- A line with filled-in words (a security sweep's number, Brobot and volts) is said in two pieces:
  the filled-in start, made new, then the fixed words after it, from the next comma or sentence
  end - made once and used every time.
- On the chat page one talking bubble shows at a time: a bubble keeps its turn until its words are
  said (waiting for its voice, or up to 15 s once shown), and the bubbles after it wait, in order.

## (music), the djent and the sting
- `(music)` at a line's start plays the djent (dJent3b.wav) before the words, at its end after them; it's shown
  (for deaf viewers), never said.
- The sting is grunge.wav: a wonky mic line.
- Each produced sound has its own level, live: `chat_audio.file_levels`, `system-set <name>-level 80%` (e.g. `fart1-level`, `djent3b-level`, `grunge-level`), then F5.
- Each bubble kind's own sound: `bubble_sounds` in the settings.

## Volume
- **One master:** `chat_audio.volume`. Every sound the page plays follows it.
- Every other volume is the master (`""`) or a share of it (`"40%"`): turn the master, they all
  turn.
- Live voices and mic recordings are evened as they're made, to `chat_audio.loudness_lufs` and
  under `chat_audio.normalize_db`. Hand-made sounds (the djent, the sting, song sounds) play as made.
- From the chat: `system-set master-volume 35%`.
- **Cozmo voices:** `cozmos.loudness` lifts speech for the Cozmo's small speaker, and leaves the
  quiet sounds as they are (below -28 dB) - a voice's breath after a word stays a breath, not an
  "s" ("Bum", not "Bums").
- **Cozmo sounds:** sent at the Cozmo's own rate, `cozmos.sound_rate` (22320), so its bridge plays them
  at once; at another rate it converts them first (1.2 s for the Bingo Test's rattle).
- **Scout voices:** `scouts.volume`, with a limiter so loud lines don't clip.

[Back to ALIAS-PLAY-STUDIO](../ALIAS-PLAY-STUDIO.md)
