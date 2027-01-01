# Contributing to GOPOD

- **words:** contributing, contribute, how to help, pull request, add a card
- **summary:** You don't need to write Go to help.

---

You don't need to write Go to help. If you own a Vector and like a laugh, you have something
to add. Pick a level, fork, and send a pull request - or just tell me about it:
contact@crushn8r.ca.

## Easy: no code

| Do this | Where |
|---|---|
| Write a topic: a few lines the Brobots can reveal, and the words that bring it up | copy [`_topic_cluster/`](goverlord/wire_pod_overlay/chipper/gopod_probes/topic_clusters/_topic_cluster/README.md) |
| Try the asks and say what the Brobots got wrong | [BROBOT_ASKS.md](docs/BROBOT_ASKS.md) |
| Fix a doc that tripped you up | any `.md` file |
| Tell us what hardware you tried, and what worked | an issue, or the email above |

## Intermediate: a card or a song

| Do this | Where |
|---|---|
| A new persona: a voice, a job, a key on the numpad | [`personas/`](goverlord/wire_pod_overlay/chipper/gopod_probes/topic_clusters/personas/README.md) |
| A song or scripted show | `goverlord/runtime/songs/_new_song/`, and [ALIAS-PLAY-STUDIO.md](docs/ALIAS-PLAY-STUDIO.md) |
| A game of your own: chapters, topics, scoring | the topic template above, and [the game card](docs/alias_play_studio/06_CAST_AND_GAME.md) |

## Advanced: code and hardware

| Do this | Where |
|---|---|
| Run GOPOD on another machine (a PC, a Pi) | [GOPOD_YOURSELF.md](docs/GOPOD_YOURSELF.md) |
| New moves and scenes for the Cozmos and the Moorebot Scouts (their bodies work) | [Scouts and Cozmos](docs/alias_play_studio/scouts-and-cozmos/README.md) |
| Wire-Pod overlay, the chat page, the tests | [WIRED-POD.md](docs/WIRED-POD.md) |

## Before a pull request

- **Run the tests.** The deploy runs them first and stops on a failure:
  `goverlord/wire_pod_overlay/deploy_overlay_build.sh`.
- **On the rig, `system-audit`** in the chat checks everything at once.
- **Keep it public-safe.** No keys, tokens, robot serials, addresses or logs in the repo.
- **One change per pull request,** said plainly: what it does, and how you tried it.
- **Wire-Pod stays untouched.** GOPOD changes only its own overlay files.

MIT licensed, like Wire-Pod. Thanks for building with us.
