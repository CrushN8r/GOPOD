# LLM Warm Template

**Status:** WIP
- **summary:** The master opener LLM warm template.

---

The master opener LLM warm template. Copy this folder to `<number>_<name>/` and give its
knobs.json its own `song_id`. The standard is
[ALIAS-PLAY-STUDIO.md](../../../../../docs/ALIAS-PLAY-STUDIO.md).

- **The lines** live here (`## STEP` / `> TEXT:`), **the steps** in [knobs.json](knobs.json).
  Both files name the same steps.
- `(music)` in a line is shown for deaf viewers and never said.
- `llm_song_0104` plays the `_llm_song` folder's run (the lines between "Voices ready" and "LLM ready"); swap that folder to change them.
- `"volume"` on a step in knobs.json: `"default"` (chat_audio.volume) or a percentage of it
  (`"50%"`).
- A step with no words keeps an empty `> TEXT:`.

---

## SECTION: WARM UP

## STEP goverlord_warm_0101

> TEXT: Voice files generation check.

## STEP goverlord_warm_0102

> TEXT: Voice files generated. Language Model Loading

## STEP goverlord_warm_wait_0103

> TEXT:

## STEP llm_song_0104

> TEXT:

---

## SECTION: READY

## STEP goverlord_warm_ready_0105

> TEXT: Language Model Loaded, Master CrushN8r. Your move. (music)

## STEP goverlord_djent_0106

> TEXT:
