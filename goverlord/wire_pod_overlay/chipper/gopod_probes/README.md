# gopod_probes

- **summary:** GOPOD's content and tools for the Brobots chat.

---

GOPOD's content and tools for the Brobots chat. Wire-Pod reads them from here.

- `chapters/` — the game's topics: one folder per chapter, one file per topic (its
  trigger words, facts, pictures and value points). The format is at the top of
  `gopod_chapters_folder.go`. `chapters/_always/` holds topics outside the chapters: the
  surprise eggs, and a song's own value points (`05_nap.txt`, `06_bingo_test.txt`).
- `_topic_cluster/` — the template for a new topic cluster (a chapter): copy it into
  `chapters/`. Its README explains every line.
- `foundation_packs/gopod_core.txt` — GOPOD's facts, in every Brobot prompt.
- The questions a dry run asks are on the topic cards themselves, as `ask 1:`, `ask 2:` head lines (read at load as `game_questions`).
- `speech/speech_rules.md` — the pronunciation list and the song speech rules the songs and the
  chat read.
- `stage_directions.json`, `actionParameter-failures-list.txt`
  — speech rules the Go code reads.
- `locks/persona_soft_lock.json` — the soft-locked personas (the Brobots' and the Gomads'),
  flavour lines and temperatures; a change needs the operator's word, then `GOPOD_RELOCK=1`.
- `tools/` — the room mic service, the reporter voice worker (Kokoro, with a host's pitch via
  sox), the page replay check, the draft and take-sheet
  renderers, the voice-command and song-stop scripts, and small direct-SDK helpers
  (`direct_sdk_*.go`, built with `build_direct_sdk_tool.sh`).

Run output (`demo_runs/`) and compiled binaries are not tracked. No secrets
live here.

## Folders
1. [Admin run](admin_run/README.md)
2. [Foundation packs](foundation_packs/README.md)
3. [Probers list](probers_list/README.md)
4. [Speech](speech/README.md)
5. [Topic clusters](topic_clusters/README.md)
6. [Probe tools](tools/README.md)
