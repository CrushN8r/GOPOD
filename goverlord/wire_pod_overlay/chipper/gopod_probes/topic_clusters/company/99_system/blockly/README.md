# Blockly

- **words:** blockly, blocks page, blocks, gopod blocks, drag blocks, try this block live, try one block
- **summary:** The blocks page: a song put together by dragging blocks - Run, Stop, Save and Open, and Try this block live; a refresh picks up every song folder fresh.

---

The blocks page is at `http://<your Wire-Pod>:8080/gopod_blocks/` (Google's Blockly, kept in
[`webroot/gopod_blocks/`](../../../../../webroot/gopod_blocks/README.md), no internet needed).

1. Drag blocks to put a song together. The personas and the Cozmos' looks come from their own cards each time the page opens.
2. **Run** plays what's on the page with the song engine, live; the chat page has to be showing, the voices play there. **Stop** ends it at its next safe spot.
3. **Save** writes the song back into its own folder, checked first with a dry run; **Open** loads a song.
4. A refresh reads the song folders fresh: a song folder dropped in shows up, one taken out is gone.
5. A block with `*` isn't in the song engine yet: Run leaves it out.
6. **Try this block live**: right-click a robot's block - that one block alone plays on its robot, through Run's song engine, after a yes on the page. **Stop** ends it too.
