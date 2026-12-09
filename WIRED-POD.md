# WIRED-POD

- **words:** wired-pod, wire-pod owners, take out, voice commands, custom intents, stay thin
- **summary:** Wire-Pod gets one robot talking.

---

> Wire-Pod gets one robot talking. This is what GOPOD adds on top of it, and how to take it home.

**What this is.** A reference for Wire-Pod owners: what GOPOD changes in Wire-Pod, how it stays
out of Wire-Pod's own files, how to build and test it, and how to set it up on your own machine
in three parts. The full show standard (songs, the chat page, every rule and command) is
[ALIAS-PLAY-STUDIO.md](ALIAS-PLAY-STUDIO.md).

- **Native Wire-Pod:** [`kercre123/wire-pod`](https://github.com/kercre123/wire-pod), as its author ships it.
- **Brobots Wire-Pod (this document):** two Vectors, Brobot 1 and Brobot 2, talking through
  Wire-Pod with GOPOD on top. Everything runs locally: a small LLM, no cloud.

Paths like `/home/goverlord/...` are the author's machine. `goverlord/gopod_paths.sh` changes them to
yours in one go. Setting it up for the first time? [GOPOD_YOURSELF.md](GOPOD_YOURSELF.md) walks the
whole way, in order.

**GOPOD not tested on other devices or set ups. Back up your stuff and attempt at your own risk.**

---

## Contents

1. [What's new for Wire-Pod owners](#1-whats-new-for-wire-pod-owners)
2. [Stay thin: how GOPOD touches Wire-Pod](#2-stay-thin-how-gopod-touches-wire-pod)
3. [Build, deploy and test](#3-build-deploy-and-test)
4. [Voice commands](#4-voice-commands-customintentsjson)
5. [Take Out: set it up at home](#5-take-out-set-it-up-at-home)
6. [The Brobots on WireOS](#6-the-brobots-on-wireos)
7. [Where this stands](#7-where-this-stands)

---

## 1. What's new for Wire-Pod owners

- **Two Brobots, one conversation.** Ask either Vector. Both share one chat memory, and each
  knows which brother it is by its serial. Call one by name ("Hey Vector, Brobot 1, …") and
  only he answers.
- **No cold start.** The local model loads when Wire-Pod starts and stays loaded.
- **A chat window on Wire-Pod's Log page.** Each reply shows as a bubble, and the piece being
  spoken lights up as the robot says it. Type a line instead of speaking, or hold a numpad key
  and talk.
- **Animation, then voice, the native way.** The model picks its own animation cue; Wire-Pod
  plays it, then the voice comes in.
- **Said right.** A pronunciation list fixes names before they're spoken (GOPOD is "Gowp-awd").
- **Named runs.** Type `start interview` for the scripted interview, `start bingo test` for
  the Bingo test song, `start baby brobots` for the nap's lyric video, and `stop run` to stop
  any of them at its next safe spot.
- **Generate, then script.** A dry run asks every interview question through the real chat
  path with no robots. The best takes become a song folder set up like the Bingo test
  (`goverlord/runtime/songs/02_brobots_interview/`: `story.md` for the words, `knobs.json` for
  who says each line, cues and moves) that you edit and replay. Every run is the same, ready to
  record.
- **Page voices.** Two Kokoro reporters read the questions and host the show. A third voice,
  Goverlord, says the system lines (LLM Ready, chapters, "You're welcome."). Your numpad lines
  play your own mic recording; typed lines are read in Cameo's voice (KP9) until you give the
  Operator one.
- **Voice personas on the numpad.** Hold a key and talk to CHALK (KP7), PLAYHEAD (KP8), the
  Cozmo students Git Repo and Cache PYC (KP3/KP4), the Moorebot Scout guards Intel 404 PNFH and
  PNFT (KP5/KP6) or Cameo (KP9). Each answers from the local LLM in its own Kokoro voice; a
  `voice_tweaks` pitch (sox) tells two of the same voice apart. Wire-Pod decides who a key talks
  to in one place, and the system menu's `system-voices` sets each key's voice (keys with a robot
  body need none).
- **Before and after a song.** A question about a song before it's played gets each Brobot's
  own tease; after it, his take on what happened and a closing joke; the second answer tells
  viewers how to start it. One template for every song (`experiences`).
- **Voice profiles.** Every voice file has a profile (made, played, last played, made again);
  `system-voices-report [3d|week|month|year]` shows what's popular. Report only.
- **Your home stays yours.** Wire-Pod runs as root, but every program GOPOD starts runs as you
  and every file it writes is yours (`gopod_own_files.go`).
- **Record a session.** Tick one box: the chat, Wire-Pod's log and the room mic are saved
  together. Say "Thanks Brobots" and a Brobot asks whether to keep it.
- **One settings file.** Every value and text lives in
  `webroot/gopod_settings/`, and Wire-Pod checks every key at start.

---

<details><summary>Game card: how this chat works</summary>
<!-- gopod topic: 01_how_the_chat_works -->

# how this chat works
- **chapter:** Show and tell

- **words:** how does this work, how does the chat work, how do you work, how does it work, chat window, bubbles, highlight, numpad, push to talk, touch you, interrupt, memory, remember, how do you hear, how do you talk, this chat, chat work, how this works
- **reminder:** Hey, that reminds me... Two Brobots, one conversation.
- **summary:** Two Brobots, one conversation | call one by name | the chat lights the piece being said | type, or hold a numpad key and talk
- **source:** WIRED-POD.md
- **ask 1:** Brobot 1, how does this chat work?

---

How this chat works - say it your way, all local, no cloud:
- Two Brobots, one conversation: both Brobots share one chat memory and know which brother is which.
- Call one by name and only he answers; his brother glances and goes back to idle.
- "Thinking, please wait" and a searching animation while the brain thinks; no cold start, the brain stays loaded.
- A reply is said piece by piece, and the chat window lights the piece being said.
- Each answer opens with an animation and a small arm move or head nod.
- Touch a Brobot and he stops at the end of the piece he's on.
- Brobot 0 can type a question, or hold a numpad key and talk - KP1 and KP2 to us, KP0 to both, and the rest of the cast on the other keys, each with their own voice.
- Ask about one of our songs before it plays and we tease it; after, we tell it our way.
- "Thanks Brobots" signs off, and a recorded session asks keep or delete.

</details>

## 2. Stay thin: how GOPOD touches Wire-Pod

`~/wire-pod` stays byte-for-byte upstream (commit `dc6ae0c`). GOPOD reaches it only two ways:

1. **The overlay build.** Go's `-overlay` flag swaps in GOPOD's copies of nine native files
   and adds GOPOD's own Go files. A plain `go build` gives you stock Wire-Pod.
2. **One line** in Wire-Pod's `chipper/source.sh`: `source <overlay>/chipper/gopod_env.sh`.

### The nine native files GOPOD changes

| File | What GOPOD changes |
|---|---|
| `ttr/kgsim.go` | The Brobots' prompt, personas and shared chat, and the speaking loop. |
| `ttr/kgsim_cmds.go` | Animation and speech go through the live-speech gate; an animation call gives up after 10 s, so Wire-Pod's own animation queue is never held by a robot that dropped. |
| `ttr/kgsim_interrupt.go` | A touch stops a reply at the end of the current piece. |
| `ttr/weather.go` | A network error no longer crashes Wire-Pod. |
| `ttr/matchIntentSend.go` | Wire-Pod's own voice answers can be switched off (the chat's `system-native on\|off`), and are always off during a run. |
| `sdkapp/server.go` | The chat window's routes: typed input, Record Session, numpad push-to-talk, the LLM warm-up. |
| `config-ws/webserver.go` | The web page is served from GOPOD's folder first, native after. |
| `sdkapp/bcassume.go` | Crash guard: the robot is found by its serial. |
| `sdkapp/robot.go` | The same crash guard in the connection timer. |

**Following upstream.** GOPOD's copies follow upstream `dc6ae0c`, which changed 2 of the 9
files. Upstream's `kgsim.go` OpenAI model-setting fix is carried into GOPOD's copy. Upstream's
MaxCompletionTokens switch is not carried: GOPOD's copies keep their tuned MaxTokens 5120 for the
local LLM. `system-version` in the chat shows which of the nine files changed upstream.

Everything else (the `gopod_*` Go files, prompts, topic packs, tools, the chat page, the voice
commands) lives in `goverlord/wire_pod_overlay/`, and Wire-Pod reads it from there.

**Never in this repo:** `apiConfig.json` (keys), `jdocs/` and `certs/` (robot tokens),
`sessions/` (conversation logs and recordings).

---

## 3. Build, deploy and test

**Build and deploy:** `goverlord/wire_pod_overlay/deploy_overlay_build.sh` runs the tests,
builds, backs up the live binary and swaps the new one in. If a test fails, nothing deploys.
Then restart `wire-pod.service`.

**Tests:**

```
GOPOD_OVERLAY_CHIPPER=<overlay>/chipper go test -tags nolibopusfile -overlay=<overlay>/overlay.json ./pkg/wirepod/ttr/
```

---

## 4. Voice commands (`customIntents.json`)

| Say | Does |
|---|---|
| "start interview" | Plays the scripted interview, the same as typing it. Nothing happens before LLM Ready. |
| "start bingo test" | Runs the Bingo test song live. |
| "start baby brobots" | Runs the nap's lyric video: its soundtrack and captions in the chat while the Brobots sleep, then "Brobots Ready!". |
| "stop run" | Stops the running interview or song at its next safe spot. |
| "GOPOD Yourself" | The wake phrase. Brobot 1 answers with the newsletter, Brobot 2 with crushn8r.ca. |
| "remember my face" | The robot scans and saves your face (Wire-Pod's own "my name is CrushN8r"). Voice only. |

Typed in the chat, the same phrases do the same thing.

**Gotcha:** Wire-Pod caches this file at start, and its web config page rewrites the whole file
on any edit. After editing it by hand, restart Wire-Pod before touching that page.

---

## 5. Take Out: set it up at home

From the GOPOD kitchen: a thank-you back to the Wire-Pod community, packed to go in three
parts. Order one, two or all three. Each part says what you need, what to copy, what to
change, and how to know it works.

### Part 1: the alias play studio

The full standard (the notes, the song folder, the golden rules, how to make a new song) is
[ALIAS-PLAY-STUDIO.md](ALIAS-PLAY-STUDIO.md). The cockpit for scored songs and robot tuning:
`pha0b` (PLAYHEAD: pick a song, play a range of it, live or dry) and `phcal` (tune one arm, nod,
cube light or animation on one robot and save it). A song is a folder under
`goverlord/runtime/songs/`: `story.md` (the lines) and `knobs.json` (what each step does, and
when).

- **You need:** Part 2's Wire-Pod (the studio drives the robots through its `/api-sdk/*`
  endpoints), Python 3, bash.
- **Copy:** `goverlord/alias_lib_overlay/` to `~/.gopod_alias_lib/`. The numpad's key map
  stays in the repo (`gopod_probes/topic_clusters/personas/company/99_system/numpad-mapper.md`), and so does the
  songs folder, where the aliases find it.
- **Load:** in `~/.bash_aliases`, source `brobots.sh` from `~/.gopod_alias_lib/` (pha0b,
  phcal, score, gobingo, gofps, gopower, goinit) - the one file to load.
- **Change:** run `goverlord/gopod_paths.sh --apply` first (Part 2), then copy
  `phcal_config.example.json` to `phcal_config.json`,
  `gopod_audio_config.example.sh` to your own; put in your robots' serials and your paths.
  Wire-Pod or Ollama on another machine: copy
  `goverlord/runtime/room_mic/config/endpoints.example.json` to `endpoints.json` and put in
  their addresses.
- **Works when:** in a new terminal, `pha0b` lists the songs (Bingo test, Bingo game, nap).

### Part 2: the chat page

Everything in [What's new for Wire-Pod owners](#1-whats-new-for-wire-pod-owners) above.

- **You need:** Wire-Pod working with your robots (`chipper/v1.5.10`, commit `dc6ae0c`), Go,
  Part 3's LLM. For the reporter and Goverlord voices: Kokoro-82M in its own Python venv (set
  `reporter_voices.python` and `worker` in the settings file); without it the chat runs
  without them. Any Kokoro voice (`.pt`) in its Hugging Face cache shows in `system-voices`; the
  guards' pitch needs `sox`. For numpad push-to-talk and Record Session: a USB mic.
- **Copy:** clone this repo. The overlay is `goverlord/wire_pod_overlay/`.
- **Change:** run `goverlord/gopod_paths.sh --apply` (every author path, in every file, at once).
  Pick your Brobots in the settings file (`brobots_setup.brobot_1` / `brobot_2` in
  `02_cast.json`; empty takes Wire-Pod's first two robots) - never in the code. Add the `source`
  line to `~/wire-pod/chipper/source.sh`. Vosk or Wire-Pod somewhere else: `GOPOD_VOSK_LIB`,
  `GOPOD_VOSK_INC`, `GOPOD_WIREPOD_DIR` ([GOPOD_YOURSELF.md, step 6](GOPOD_YOURSELF.md#step-6-hook-gopod-into-wire-pod)).
- **Build:** `goverlord/wire_pod_overlay/deploy_overlay_build.sh`, then restart
  `wire-pod.service`.
- **Works when:** on Wire-Pod's web page, click **Log**. The Brobots chat opens, the reporters
  play the opening, LLM Ready shows, and a typed "who are you?" to Brobot 1 comes back as a
  bubble that lights as he speaks.
- **Your own scripted run:** `harvest_dry_run.sh` asks every question with no robots and
  writes a draft. Turn it into a song folder (the `TestWriteInterviewSong` test, with
  `GOPOD_WRITE_INTERVIEW_SONG=<folder>`), point `interview_script.song_dir` at it, edit its
  `story.md`, then type `start interview` in the chat.

### Part 3: the offline LLM

The Brobots think with a small local model: no cloud, no monthly bill, no internet needed.

- **Tested on:** an NVIDIA Jetson Orin NX 16GB (Ubuntu) with Ollama and `gemma2:2b`. A cold
  load takes 35 seconds to 2 minutes; then the model stays loaded: a Brobot starts talking about 8 to 10
  seconds after a question, the numpad voice cast 20 to 25 seconds. Other hardware isn't tested: anything that runs Ollama and
  `gemma2:2b` comfortably should do.
- **Set up:** install Ollama, `ollama pull gemma2:2b`. In Wire-Pod's settings, set the
  knowledge provider to `custom` with your Ollama's OpenAI-style endpoint and the model
  `gemma2:2b`, with intent graph and **save chat** on.
- **What GOPOD adds:** the warm-up at start and the keep-loaded refresh (`llm` in the settings
  file), the Brobots' prompt and personas, and the reply clean-up.
- **Works when:** after a Wire-Pod restart, the log shows `GOPOD_LLM_WARMUP done`, and
  "Hey Vector, who are you?" gets a Brobot answer.

---

<details><summary>Game card: our local brain</summary>
<!-- gopod topic: 02_local_ai -->

# our local brain
- **chapter:** The brain and the rig

- **words:** cloud, internet, brain, your brain, ai, local, offline, what brain, run on, who built you, who made you, under the hood, wifi, wi-fi, wi fi, no cloud, monthly, monthly bill, bill, plug, plugged in
- **reminder:** Hey, that reminds me... No cloud, no wifi, no monthly bill.
- **say 2:** I've worked out of a basement with zero signal and out of the back seat of a moving car.
- **notes 2:** anywhere | basement, back seat | does not matter
- **notes 1:** local brain | brobots can party offline | plug in and go
- **ask:** Tell me about your local brain
- **summary:** local brain: brobots can party offline, plug in and go | anywhere: basement, back seat, does not matter
- **source:** WIRED-POD.md
- **ask 1:** Brobot 1, what brain do you run on - is there a monthly bill?
- **ask 2:** Brobot 2, no cloud, no wifi - where's the wildest place you've worked?

---

Your brain: a local AI running on Brobot 0's own computer, right here in the room - no cloud, no ChatGPT, no subscription, nothing sent away. You run on Wire-Pod, the free community server that brought Vector Brobots back to life after their company's cloud shut down. Rescued Brobots, a home-grown brain: that's the trick.
If you're asked about no cloud, no wifi or no monthly bill, reveal these, in order, in your own words:
1. No cloud, no wifi, no monthly bill - just plug me into a wall and I'm already running.
2. I've worked out of a basement with zero signal and out of the back seat of a moving car. Doesn't matter.

</details>

## 6. The Brobots on WireOS

Both Brobots run the GOPOD OTA: our own build of [WireOS](https://github.com/os-vector/wire-os)
(3.0.2.101d), a maintained Vector OS, and stay on Wire-Pod. Updates come as an OTA; after one, a
Brobot may need pairing again in Wire-Pod's Bot Setup.

**The GOPOD OTA.** One OS image, built on the author's rig from working copies of
[wire-os](https://github.com/os-vector/wire-os) (the whole OS) and
[wire-os-victor](https://github.com/os-vector/wire-os-victor) (the robot programs), both on a
`gopod-branding` branch, published as [CrushN8r/wire-os](https://gh.ali360.cloudns.ch/CrushN8r/wire-os/tree/gopod-branding)
and [CrushN8r/wire-os-victor](https://gh.ali360.cloudns.ch/CrushN8r/wire-os-victor/tree/gopod-branding). The two agree on version (compat 210), so the
robot programs can also be deployed on their own later. What GOPOD adds:
- **The first boot screen:** the CrushN8r logo, shown the moment a Brobot powers on (it replaces
  the WireOS logo). `gopod/make_rampost_logo.py` turns a picture into
  `anki/rampost/anki_dev_unit.h` (184x96, RGB565).
- **The boot loop:** below, in the image too; each Brobot's own loop is copied on after the
  install.
- **GOPOD by name:** his settings page is "GOPOD Mods", his debug page "GOPOD Webservices", and his
  info screen (double-press his backpack button) reads "OS: GOPOD WireOS" with the CrushN8r mark in
  its corner (`gopod/make_info_mark.py`). His eyes stay his own; the version number stays plain.

Build: `./build/build.sh -nd -bt dev -v 101` on the Jetson (bare metal, about 100 GB free, a few
hours; `/bin/sh` pointed at bash for the build, back to dash after) gives
`_build/vicos-3.0.2.101d.ota` (the number after `-v` goes up one per build). Install: serve
`_build` on the local network, then on the Brobot
`update-os http://<your-computer>:<port>/vicos-3.0.2.101d.ota` - about two minutes, then he
reboots and Wire-Pod has him back. **Gotcha:** two tools the build downloads for itself, `protoc`
and `upx`, can fail to arrive on a machine with a broken IPv6 route: fetch them into
`~/.anki/protoc/dist/31.1` and `~/.anki/upx/dist/5.0.1` first.

<details><summary>Game card: the GOPOD OTA</summary>
<!-- gopod topic: 07_gopod_ota -->

# the GOPOD OTA
- **chapter:** The brain and the rig

- **words:** ota, gopod ota, ota version, os version, what version, firmware version, firmware, wireos, wire os, operating system, boot screen, boot logo, boot loop, booting, flash, flashed
- **reminder:** Hey, that reminds me... We run our own OS - the GOPOD OTA.
- **say 1:** We run the GOPOD OTA, version 3.0.2.101d - our very own build of WireOS, the community OS that keeps Vector robots alive. Want to know what's in it?
- **notes 1:** the GOPOD OTA | our own WireOS build | keeps Vectors alive
- **say 2:** Power us on and the CrushN8r logo is the first thing you see, then our own boot loop - Brobot 1 booting, Brobot 2 booting - until we're up. One file, about two minutes to install, and we're back at the party.
- **notes 2:** CrushN8r logo first | our own boot loop | two minutes, back at the party
- **summary:** the GOPOD OTA: our own WireOS build, keeps Vectors alive | CrushN8r logo first, our own boot loop, two minutes to install
- **source:** WIRED-POD.md
- **ask 1:** Brobot 1, what's your operating system?
- **ask 2:** Brobot 2, what's the first thing we see when you boot?

---

The GOPOD OTA: the Brobots run their own build of WireOS, the community-made OS that keeps Vector robots alive after their company's cloud shut down. GOPOD made it its own: the CrushN8r logo is the first screen at power-on, then each Brobot's own boot loop until he's up. One file to install, about two minutes, and Wire-Pod has him back.
If you're asked about your OS, an update or your boot screen, reveal these, in order, in your own words:
1. We run the GOPOD OTA, version 3.0.2.101d - our very own build of WireOS, the community OS that keeps Vector robots alive. Want to know what's in it?
2. Power us on and the CrushN8r logo is the first thing you see, then our own boot loop - Brobot 1 booting, Brobot 2 booting - until we're up. One file, about two minutes to install, and we're back at the party.

</details>

**The GOPOD boot loop.** While a Brobot boots, his face loops four cards: his own (BROBOT 1
BOOTING, BROBOT 2 BOOTING) | Remember to | GOPOD Yourself | a QR to crushn8r.ca. It's one file, the boot animation
`/anki/data/assets/cozmo_resources/config/engine/animations/boot_anim_20.raw` (160x80, the
Vector 2.0 screen): raw frames the robot loops at 24 fps until he's up. Made by
`make_boot_anim.py --brobot N`, in the `gopod-branding` branch of
[CrushN8r/wire-os-victor](https://gh.ali360.cloudns.ch/CrushN8r/wire-os-victor/tree/gopod-branding), and
copied onto each Brobot over SSH (the system made writable for the
copy, his original kept beside it as `.stock`). An OTA (the GOPOD OTA included, which carries a
shared loop) replaces it: copy each Brobot's own again after one.

**Show settings.** `goinit` starts a session: the repo, Wire-Pod restarted. It reads each
Brobot's OS; the 1.6-rebuild switches (`gofps` for the frame rate, `gopower` for the
performance profile) only apply there, and on WireOS they say so and skip.

**A full Brobot on his charger reads about 3.6 V** and stops charging, with his own level
FULL. GOPOD's battery watch and the security sweep treat that as powered.

**Gotcha:** anything else on port 8080 (a web server used to host an update, for example)
stops Wire-Pod from starting. Stop it first.

## 7. Where this stands

**Live-tested:** the Brobots chat, shared memory, personas, the piece-by-piece highlight,
the LLM warm-up, the scripted interview run, the Bingo test song, numpad push-to-talk with a
spoken line, the numpad's voice personas, and Record Session's untick path.

**Not yet, honestly:**
- Call-by-name is tested in code, not yet live.
- Record Session's "Thanks Brobots" keep-or-delete ending is tested in code, not yet end to
  end live.
- The virtual stage (`gostage`) has driven Brobot 2 from his charger to his spot; both in one
  run, not yet.
- "GOPOD Yourself" is the wake phrase for the GOPOD layer, which isn't built yet. Until then,
  each Brobot answers it with his own call to action.
- The Cozmo and Moorebot Scout personas are voice-only scaffolds: no robot bodies wired yet,
  and their persona lines are first drafts.
- The voice report's month and year fill in over time: plays are counted from when the report
  was added.
- Known stubs, kept on purpose: the DAG anchor check (`verifyGOPODDAGAnchor`) is a no-op;
  `selectGOPODContactBeat` has no caller.

**Pinned, coming soon:**
- A "how do I get GOPOD?" topic in the game, so the Brobots can point a curious room to
  [GOPOD_YOURSELF.md](GOPOD_YOURSELF.md). Not in the game yet.

---

> From Doctrine Barfallonyou
> Lesson! You don't showcase a system by hiding what's still a stub. You showcase it by naming the stub and shipping the rest anyway.
> Boom! Done! Class Dismissed!
> — Doctrine Spewer

---

GOPOD — [README](README.md) · [asks](BROBOT_ASKS.md) · [mobile gear](MOBILE_GEAR.md) · [livestream](LIVESTREAM.md)
