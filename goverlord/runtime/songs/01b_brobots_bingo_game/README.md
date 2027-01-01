# DOC & PIP's Bingo game (work in progress)

- **summary:** Chocolate Bingo, hosted live by DOC, with PIP.

---

Chocolate Bingo, hosted live by DOC, with PIP. Not the Brobots' scripted Bingo test song (that's
`01a_brobots_bingo_test/`).

- **Start it:** run `gobingo` (Take Out part 1). It runs the game silent.
- **How it plays:** the deck is shuffled and DOC says he's ready. The first touch draws a
  number and starts drawing one every 3 seconds. The backpack button ends early and reveals the
  rest of the deck.
- **PIP reacts:** `bingo_reactor/` watches the draws and plays an angry animation on
  PIP's robot (Brobot 2). `gobingo` starts and stops it alongside the game.
- **What's here:** `cmd/main.go`, `pkg/intents/voicecommand_lottery.go` and
  `pkg/intents/gopod_chat_envelope.go` (GOPOD's edits, the source of truth), and the built
  binary `bin/vectorx-gobingo`.
- **Building:** these files have no `go.mod` of their own. Copy them over a
  [vectorx](https://github.com/fforchino/vectorx) clone, run `go build -o <out> cmd/main.go`
  there, and copy the binary back to `bin/`.
- **The chat file:** `gobingo` passes the room mic's chat file (`--chat-file`), the one
  `bingo_reactor/` watches; the built binary's own default is an older path.
- **Known issue:** an Error 915 display/audio conflict in vectorx's own Bingo code. It doesn't
  show while the game runs silent.

Based on [vectorx](https://github.com/fforchino/vectorx) by Filippo Forchino, MIT licensed:
see `LICENSE` here and [THIRD_PARTY_LICENSES.md](../../../../docs/THIRD_PARTY_LICENSES.md).

## Folders
1. [Bingo game binary](bin/README.md)
2. [Bingo reactor](bingo_reactor/README.md)
3. [Bingo game entry](cmd/README.md)
4. [Bingo game intents](pkg/intents/README.md)
