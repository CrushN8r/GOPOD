const el = (id) => document.getElementById(id);
const workspace = Blockly.inject("blocks", {
  media: "blockly/media/", trashcan: true, sounds: false, zoom: { controls: true, startScale: 1 },
  toolbox: { kind: "flyoutToolbox", contents: ["part", "persona", "together", "wake", "arm_cue", "nod", "wave", "wait", "say", "ready", "host_say", "cozmo_look", "system_step", "keep_delete"].map((type) => ({ kind: "block", type })) },
});
workspace.addChangeListener(Blockly.Events.disableOrphans);
const KEY = "gopod_blocks_opener";
const load = (state) => {
  Blockly.serialization.workspaces.load(state, workspace);
  const song = workspace.getBlocksByType("song")[0];
  if (!song) return;
  song.setDeletable(false);
  const at = song.getRelativeToSurfaceXY();  // the song opens at the top left, next to the blocks
  workspace.scroll(30 - at.x * workspace.scale, 30 - at.y * workspace.scale);
};
const state = () => Blockly.serialization.workspaces.save(workspace);

// What was on the page last time comes back; the first time, the starter.
try { load(JSON.parse(localStorage.getItem(KEY)) || STARTER_STATE); } catch { load(STARTER_STATE); }
workspace.addChangeListener((e) => { if (!e.isUiEvent) localStorage.setItem(KEY, JSON.stringify(state())); });

el("save").onclick = () => {
  const a = document.createElement("a");
  a.href = URL.createObjectURL(new Blob([JSON.stringify(state(), null, 2)], { type: "application/json" }));
  a.download = `${toSong(workspace).knobs.song_id}.json`;
  a.click();
  setTimeout(() => URL.revokeObjectURL(a.href), 1000);
};
el("open").onclick = () => el("file").click();
el("file").onchange = async () => {
  const before = state(), [file] = el("file").files;
  el("file").value = "";
  if (!file) return;
  try { load(JSON.parse(await file.text())); if (!toSong(workspace)) throw 0; }
  catch { load(before); alert("That file isn't a saved song from this page."); }
};
el("songs").append(...Object.keys(SONGS).map((name) => new Option(name)));
el("songs").onchange = () => {
  const name = el("songs").value;
  el("songs").value = "";
  if (name && confirm(`Put "${name}" on the page? What's there now is replaced.`)) load(SONGS[name]);
};
// Folds every part to one line each, or opens them all again.
el("fold").onclick = () => {
  const parts = workspace.getBlocksByType("part"), fold = parts.some((b) => !b.isCollapsed());
  parts.forEach((b) => b.setCollapsed(fold));
};
// Run: the song engine plays what's on the page; Stop: it ends at its next safe spot.
const note = (text) => { el("note").textContent = text; };
el("run").onclick = async () => {
  const song = toSong(workspace);
  if (!song || !confirm("Run this song? The robots will move and speak.")) return;
  song.knobs.steps = song.knobs.steps.filter((s) => !NOT_YET.includes(s.note));
  el("run").disabled = true;
  note("Starting...");
  try {
    const answer = await fetch("/api-sdk/gopod_blocks_run", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(song) });
    if (!answer.ok) throw 0;
    const { ok, why } = await answer.json();
    note(ok ? "Started. Keep the Wire-Pod chat showing: the voices play there." + (song.notYet ? " The * blocks are left out." : "") : why);
  } catch { note("Run works only on the page Wire-Pod serves, on your own machine."); }
  el("run").disabled = false;
};
el("stop").onclick = async () => {
  try {
    const { stopped } = await (await fetch("/api-sdk/gopod_escape", { method: "POST" })).json();
    note(stopped ? "Stopping at the next safe spot." : "Nothing is running.");
  } catch { note("Not stopped: no answer from Wire-Pod."); }
};
