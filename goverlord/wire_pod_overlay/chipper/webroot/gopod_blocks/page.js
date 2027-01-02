const el = (id) => document.getElementById(id);
const tools = (types) => ({ kind: "flyoutToolbox", contents: types.map((type) => ({ kind: "block", type })) });
const workspace = Blockly.inject("blocks", {
  media: "blockly/media/", trashcan: true, sounds: false, zoom: { controls: true, startScale: 1 },
  move: { scrollbars: true, drag: true, wheel: true },
  toolbox: tools(["part", "persona", "shelf_song", "together", "wake_all", "wake", "reboot", "cubewave", "arm_cue", "nod", "animation", "swivel", "sideways", "forward", "stop", "night_vision", "distance", "sees", "wave", "wait", "say", "ready", "host_say", "cozmo_look", "system_step", "keep_delete"]),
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
// One menu to open anything: the show, the crew, how they act (blocks_menus in the settings), and the
// settings, a group per settings file.
const groups = (list, by, option) => [...new Set(list.map(by))].map((name) => choices(name, list.filter((x) => by(x) === name).map(option)));
const stem = (path) => path.split("/").pop().replace(/\.md$/, "");
const crewOf = (c) => {
  for (const [title, crews] of Object.entries(MENUS.crew || {})) {
    if (crews.includes("robot") && MENUS.robot.includes(c.path)) return title;
    if (crews.includes(c.crew.replace(/ /g, "_"))) return title;
  }
  for (const [title, cards] of Object.entries(MENUS.behaviours || {})) if (cards.includes(stem(c.path))) return title;
  return c.crew;
};
const order = [...Object.keys(MENUS.crew || {}), ...Object.keys(MENUS.behaviours || {})];
const crew = [...CAST].sort((a, b) => (order.indexOf(crewOf(a)) + 99) % 99 - (order.indexOf(crewOf(b)) + 99) % 99);
const settingsShown = SETTINGS.filter((s) => !isNote(s.name));
el("change").append(choices("The show - songs", SHELF.filter((s) => s.steps.length).map((s) => new Option(s.title, "song:" + s.id))),
  choices("The show - start a new one from", Object.keys(SONGS).map((name) => new Option(name, "start:" + name))),
  ...groups(crew, crewOf, (c) => new Option(c.title, "card:" + c.path)),
  ...groups(settingsShown, (s) => "Settings - " + s.about, (s) => new Option(plain(s.name), "setting:" + s.name)));
el("change").onchange = () => {
  const [kind, ...name] = el("change").value.split(":");
  el("change").value = "";
  if (kind === "start") {
    if (confirm(`Put "${name.join(":")}" on the page? What's there now is replaced.`)) load(SONGS[name.join(":")]);
    return;
  }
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
// The repo by its head cards' titles: each group's folder and the folders under it (blocks_menus.folders),
// everything else one line each under "Code and files"; the inner workings (folders_hidden) left out.
const hidden = (p) => p.split("/").some((part) => (MENUS.folders_hidden || []).includes(part));
const homes = Object.entries(MENUS.folders || {});
const homeOf = (p) => homes.filter(([, at]) => p === at || p.startsWith(at + "/")).sort((a, b) => b[1].length - a[1].length)[0];
const depth = (p, at) => (p === at ? 0 : p.slice(at.length + 1).split("/").length);
const folderGroups = homes.map(([title, at]) => choices(title, FOLDERS.filter((f) => !hidden(f.path) && homeOf(f.path)?.[1] === at && depth(f.path, at) <= (MENUS.folders_deep ?? 1))
  .map((f) => new Option("\u00a0\u00a0".repeat(depth(f.path, at)) + f.title, f.path))));
const code = FOLDERS.filter((f) => !hidden(f.path) && !homeOf(f.path) && f.path !== "." && f.path.split("/").length <= (MENUS.code_deep ?? 3) && !homes.some(([, at]) => at.startsWith(f.path + "/")));
el("repo").append(new Option("Back to my song", "back"), new Option("GOPOD", "."), ...folderGroups,
  choices(MENUS.code || "Code and files", code.map((f) => new Option(f.path, f.path))));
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
// Try one block live: right-click a robot's block - it plays on its robot alone, through Run's own song
// engine, after a yes here. Stop ends it the same way.
const TRY = ["wake", "arm_cue", "nod", "animation", "swivel", "sideways", "forward", "stop", "night_vision", "distance", "sees", "wave", "say", "cozmo_look"];
Blockly.ContextMenuRegistry.registry.register({
  id: "gopod_try_block", scopeType: Blockly.ContextMenuRegistry.ScopeType.BLOCK, weight: -1,
  displayText: "Try this block live",
  preconditionFn: (scope) => (TRY.includes(scope.block.type) && !looking ? "enabled" : "hidden"),
  callback: async (scope) => {
    const one = new Blockly.Workspace();
    const top = one.newBlock("song");
    top.setFieldValue("try one block", "NAME");
    const b = Blockly.serialization.blocks.append(Blockly.serialization.blocks.save(scope.block, { addNextBlocks: false }), one);
    top.nextConnection.connect(b.previousConnection);
    const song = toSong(one);
    one.dispose();
    if (!confirm(`Try it live? ${scope.block.toString()}`)) return;
    note("Starting...");
    try {
      const { ok, why } = await post("/api-sdk/gopod_blocks_run", { knobs: song.knobs, story: song.story });
      note(ok ? "Trying it now. Stop ends it." : why);
    } catch { note("Try works only on the page Wire-Pod serves, on your own machine."); }
  },
});
el("stop").onclick = async () => {
  try {
    const { stopped } = await (await fetch("/api-sdk/gopod_escape", { method: "POST" })).json();
    note(stopped ? "Stopping at the next safe spot." : "Nothing is running.");
  } catch { note("Not stopped: no answer from Wire-Pod."); }
};
