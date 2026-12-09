# Boot and startup

- **words:** boot and startup, boot, startup, power-on, goinit, crushn8r is ready
- **summary:** What happens from power-on to "CrushN8r is Ready", in order, and how to check each step.

---

What happens from power-on to "CrushN8r is Ready", in order, and how to check each step.

## 1. The Brobots boot
Power a Brobot on: while he boots, his face loops the GOPOD boot loop (BROBOT 1 BOOTING or
BROBOT 2 BOOTING | Remember to | GOPOD Yourself | a QR to crushn8r.ca) until he's up. How it's made and put on:
[WIRED-POD.md, the Brobots on WireOS](WIRED-POD.md#6-the-brobots-on-wireos).

## 2. The session starts: `goinit`
On the rig's terminal, one word:
- the repo, the Brobots' show settings (1.6-rebuild only; a Brobot on WireOS says so and is
  skipped), the speakers and the mic routed, Wire-Pod restarted (`wpr 2`).
- Restart only between runs, never during one: `stop run` first.

## 3. Wire-Pod starts: the opener
- A new chat feed (the page clears and reloads once); every scripted voice is made.
- Click the page's speaker on, and the opener plays: the song
  [`00_llm_warming`](goverlord/runtime/songs/00_llm_warming/) - the language model warms up while
  the news crew banters.
- Its ready line, **"CrushN8r is Ready"**: the chat is open. Then the mic check.
- Detail: [the session](alias_play_studio/03_SESSION.md#wire-pod-start-and-the-opener).

## 4. While the session runs
- Every 15 s each Brobot's battery is read; low, his guard warns.
- Before every run, the guards' security sweep: both Brobots found and powered, or the run waits.
- A Brobot who can't be reached drops out: the other answers on his own. With one Vector, he's
  Brobot 1, solo.

## 5. Check it
| Check | How |
|---|---|
| Everything, no robot moved | `system-audit` in the chat |
| Every voice on the numpad, live | `system-comm-check` in the chat (or said to KEYS) |
| Wire-Pod's own log | `journalctl -u wire-pod` |
| Robot powered but not ready | a Brobot can be awake before Wire-Pod, and Wire-Pod up before the model is warm: wait for "CrushN8r is Ready" |

[README](README.md) · [GOPOD_YOURSELF.md](GOPOD_YOURSELF.md) · [WIRED-POD.md](WIRED-POD.md)
