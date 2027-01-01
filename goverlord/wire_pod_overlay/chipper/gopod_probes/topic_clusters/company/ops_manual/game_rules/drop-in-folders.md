# Drop-in folders

- **words:** drop-in folders, drop in, drop out, drop-in, required folders, anchor folders, add a folder, remove a folder
- **summary:** Where folders drop in and out of GOPOD: the anchor folders, the required or drop-in flag on every folder's head card, and the rules a drop-in plays by.

---

1. The anchors - the places a folder drops in or out, picked up from what's there, no list to change: the chapters (company/ops_manual/4_go_for_it/), the songs (goverlord/runtime/songs/) and the studio's pages (docs/alias_play_studio/).
2. Every folder in an anchor says what it is on its head card (a chapter's chapter.md, a song's story.md, any other folder's README.md), right under its summary: `- **folder:** required` - GOPOD's own, the game needs it - or `- **folder:** drop-in` - it can come and go.
3. Required: chapters 01 to 13 (GOPOD's own story), the always-in-play cards (_always), the song runner (tools), the studio's folders and the anchors themselves.
4. Drop-in: chapters 14 and up (the local businesses), every song, and the new-song template (_new_song) - a song copied from it starts as a drop-in.
5. A drop-in plays by the card template ([Card schema](../schemas/card-schema.md)): value points after `---`, each with its own question (ask N); its cards' words lead with its own name ("laptop doctor drop off"), so a question that names it lands on the card that answers it.
6. A card outside a drop-in folder links only to an anchor's head card, never into the drop-in, its head card neither - an anchor finds its drop-ins from what is in the folder, it does not list them - so taking one out breaks nothing. The generated card index (BROBOT_ASKS.md) lists every card.
