const el = (id) => document.getElementById(id);
const tools = (types) => ({ kind: "flyoutToolbox", contents: types.map((type) => ({ kind: "block", type })) });
const workspace = Blockly.inject("blocks", {
  media: "blockly/media/", trashcan: true, sounds: false, zoom: { controls: true, startScale: 1 },
  move: { scrollbars: true, drag: true, wheel: true },
  toolbox: tools(["part", "persona", "shelf_song", "together", "wake", "arm_cue", "nod", "animation", "swivel", "sideways", "night_vision", "wave", "wait", "say", "ready", "host_say", "cozmo_look", "system_step", "keep_delete"]),
});
workspace.addChangeListener(Blockly.Events.disableOrphans);
const KEY = "gopod_blocks_opener";
let looking = false;  // a folder is on the page: the song stays kept, and nothing runs
const SONG_TOOLS = workspace.options.languageTree;
let toolsNow = SONG_TOOLS, opened = "";  // what's on the page when it was opened, as Save would send it
const load = (state, look = false, own = SONG_TOOLS) => {
  looking = look;
  if (toolsNow !== own) workspace.updateToolbox(toolsNow = own);
  Blockly.serialization.workspaces.load(state, workspace);
  const song = workspace.getBlocksByType("song")[0] || (look && workspace.getTopBlocks(true)[0]);
  if (!song) return;
  song.setDeletable(false);
  const at = song.getRelativeToSurfaceXY();  // the song opens at the top left, next to the blocks
  workspace.scroll(30 - at.x * workspace.scale, 30 - at.y * workspace.scale);
  opened = JSON.stringify(sends());
};
// What Save sends: the card or the settings on the page, or the song when it's one from the shelf.
const sends = () => toSave(workspace) || toSong(workspace)?.saves || null;
const leave = () => !looking || JSON.stringify(sends()) === opened || confirm("Leave without saving what you changed?");
const state = () => Blockly.serialization.workspaces.save(workspace);

// What was on the page last time comes back; the first time, the starter.
try { load(JSON.parse(localStorage.getItem(KEY)) || STARTER_STATE); } catch { load(STARTER_STATE); }
workspace.addChangeListener((e) => { if (!e.isUiEvent && !looking) localStorage.setItem(KEY, JSON.stringify(state())); });

const post = async (path, body) => {
  const answer = await fetch(path, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(body) });
  if (!answer.ok) throw 0;
  return answer.json();
};
// A song, a card or a settings group as it is in GOPOD now, on the page.
const openOne = async (kind, name) => {
  const answer = await fetch(`one?kind=${kind}&name=${encodeURIComponent(name)}`, { cache: "no-store" });
  if (!answer.ok) return note("That can't be read: no answer from Wire-Pod.");
  const one = await answer.json();
  if (kind === "song") load(shelfState(one));
  else if (kind === "card") load(cardState(one), true, tools(["line", "line_part"]));
  else load(settingState(one), true, tools(["item"]));
  note(kind === "song" ? "Change it, Run to try it, Save to keep it." : "Change it, then Save. Your song is kept.");
};
// Save: back into GOPOD (checked first; Undo puts it back). A song of your own, not on the shelf yet, is saved as a file.
el("save").onclick = async () => {
  const sent = sends();
  if (sent) {
    if (sent.kind === "setting" && !sent.changes.length) return note("Nothing has changed.");
    note("Saving...");
    try {
      const { ok, said } = await post("/api-sdk/gopod_blocks_save", sent);
      if (ok) await openOne(sent.kind, sent.id || sent.name);
      note(said);
    } catch { note("Save works only on the page Wire-Pod serves, on your own machine."); }
    return;
  }
  if (!toSong(workspace)) return note("There's nothing here to save.");
  const a = document.createElement("a");
  a.href = URL.createObjectURL(new Blob([JSON.stringify(state(), null, 2)], { type: "application/json" }));
  a.download = `${toSong(workspace).knobs.song_id}.json`;
  a.click();
  setTimeout(() => URL.revokeObjectURL(a.href), 1000);
};
el("undo").onclick = async () => {
  if (!confirm("Put back the last thing saved?")) return;
  try {
    const { said } = await post("/api-sdk/gopod_blocks_undo", {});
    const on = sends();
    if (on) await openOne(on.kind, on.id || on.name);
    note(said);
  } catch { note("Not undone: no answer from Wire-Pod."); }
};
el("open").onclick = () => el("file").click();
el("file").onchange = async () => {
  const before = state(), [file] = el("file").files;
  el("file").value = "";
  if (!file) return;
  try { load(JSON.parse(await file.text())); if (!toSong(workspace)) throw 0; }
  catch { load(before); alert("That file isn't a saved song from this page."); }
};
const choices = (title, list) => { const g = document.createElement("optgroup"); g.label = title; g.append(...list); return g; };
el("songs").append(...Object.keys(SONGS).map((name) => new Option(name)));
el("songs").onchange = () => {
  const name = el("songs").value;
  el("songs").value = "";
  if (name && confirm(`Put "${name}" on the page? What's there now is replaced.`)) load(SONGS[name]);
};
// One thing to change: a song, a persona's card, or a settings group.
const groups = (list, by, option) => [...new Set(list.map(by))].map((name) => choices(name, list.filter((x) => by(x) === name).map(option)));
el("change").append(choices("songs", SHELF.filter((s) => s.steps.length).map((s) => new Option(s.title, "song:" + s.id))),
  ...groups(CAST, (c) => c.crew, (c) => new Option(c.title, "card:" + c.path)),
  ...groups(SETTINGS.filter((s) => !isNote(s.name)), (s) => "settings: " + s.about, (s) => new Option(plain(s.name), "setting:" + s.name)));
el("change").onchange = () => {
  const [kind, ...name] = el("change").value.split(":");
  el("change").value = "";
  if (kind && leave() && (kind !== "song" || confirm("Put this song on the page? What's there now is replaced."))) openOne(kind, name.join(":"));
};
// A folder of the repo as blocks, read fresh.
const openFolder = async (path) => {
  try {
    const answer = await fetch("repo_folder?path=" + encodeURIComponent(path), { cache: "no-store" });
    if (!answer.ok) throw 0;
    load(folderState(await answer.json()), true, tools([]));
    note("Looking through GOPOD. Your song is kept.");
  } catch { note("That folder can't be read: no answer from Wire-Pod."); }
};
el("repo").append(new Option("Back to my song", "back"), ...FOLDERS.map((f) => new Option(f === "." ? "GOPOD" : f, f)));
el("repo").onchange = () => {
  const path = el("repo").value;
  el("repo").value = "";
  if (!path || !leave()) return;
  if (path === "back") { load(JSON.parse(localStorage.getItem(KEY)) || STARTER_STATE); note(""); } else openFolder(path);
};
// Folds every part to one line each, or opens them all again.
el("fold").onclick = () => {
  const parts = [...workspace.getBlocksByType("part"), ...workspace.getBlocksByType("card"), ...workspace.getBlocksByType("line_part"), ...workspace.getBlocksByType("setting_group")], fold = parts.some((b) => !b.isCollapsed());
  parts.forEach((b) => b.setCollapsed(fold));
};
// Run: the song engine plays what's on the page; Stop: it ends at its next safe spot.
const note = (text) => { el("note").textContent = text; };
el("run").onclick = async () => {
  const song = toSong(workspace);
  if (!song) return note("There's no song on the page.");
  if (song.knobs.song_type !== "bingo_capture") return note("This song has its own start: in the chat, not from here.");
  if (!confirm("Run this song? The robots will move and speak.")) return;
  song.knobs.steps = song.knobs.steps.filter((s) => !NOT_YET.includes(s.note));
  el("run").disabled = true;
  note("Starting...");
  try {
    const { ok, why } = await post("/api-sdk/gopod_blocks_run", { knobs: song.knobs, story: song.story });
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
