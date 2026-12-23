// The repo as blocks, made from what's in it now (repo.js, blocks_repo_001.py): every song on the shelf, every folder
// and card. A step, a song, a folder or a card added to the repo is here the next time the page opens.

// A song's step as a block, built from the step itself: each of its settings is a field to change; what has no field
// (a list, a group of settings) is kept as it is.
const KEPT = ["step_id", "note", "speaker", "section"];
const typed = (text) => { const field = new Blockly.FieldTextInput(text); field.maxDisplayLength = 90; return field; };  // a long line shows its start; a click shows it all
const plain = (name) => name.replace(/_/g, " ");
Blockly.Blocks.step = {
  init() { this.setColour(210); this.setPreviousStatement(true); this.setNextStatement(true); this.made = { step: {}, text: "" }; },
  saveExtraState() { return { step: stepOf(this), text: this.getFieldValue("TEXT") ?? this.made.text }; },
  loadExtraState(made) {
    this.made = made;
    const { step, text } = made;
    const top = this.appendDummyInput().appendField(`${step.speaker ? plain(step.speaker) + ": " : ""}${plain(step.note || "step")}`);
    if (text) top.appendField(typed(text), "TEXT");
    for (const [key, value] of Object.entries(step)) {
      if (KEPT.includes(key) || key.startsWith("_") || key.endsWith("about")) continue;
      const field = typeof value === "number" ? new Blockly.FieldNumber(value) : typeof value === "boolean" ? new Blockly.FieldCheckbox(value)
        : typeof value === "string" ? typed(value) : null;
      if (field) this.appendDummyInput().appendField(plain(key)).appendField(field, "own:" + key);
      else this.appendDummyInput().appendField(`${plain(key)}: kept as it is`);
    }
    this.setTooltip(step.step_id || "");
  },
};
// The step as its block says it now.
const stepOf = (block) => {
  const step = { ...block.made.step };
  for (const key of Object.keys(step)) {
    const value = block.getFieldValue("own:" + key);
    if (value !== null) step[key] = typeof step[key] === "boolean" ? value === "TRUE" : value;
  }
  return step;
};
const stepBlock = ({ step, text }) => ({ type: "step", extraState: { step, text } });

// A song that plays from the page: an ordinary one with steps. The others have their own start (the nap video, the comm check).
const plays = (s) => s.knobs.song_type === "bingo_capture" && s.steps.length > 0;
const label = (text, most = 100) => new Blockly.FieldLabel(text.length > most ? text.slice(0, most - 3) + "..." : text);
Blockly.Blocks.shelf_song = {
  init() {
    this.appendDummyInput().appendField("play the song").appendField(new Blockly.FieldDropdown(SHELF.filter(plays).map((s) => [s.title, s.id])), "SONG");
    this.setPreviousStatement(true); this.setNextStatement(true); this.setColour(45);
  },
};

const chain = (list) => list.reduceRight((next, block) => ({ ...block, ...(next && { next: { block: next } }) }), null);
const page = (...list) => ({ blocks: { languageVersion: 0, blocks: list.length ? [{ ...chain(list), x: 40, y: 30 }] : [] } });
const inside = (list) => (list.length ? { inputs: { DO: { block: chain(list) } } } : {});

// A shelf song -> its blocks: a part for each section, a block for each step. Its own settings stay with it.
function shelfState(song) {
  const parts = [];
  for (const made of song.steps) {
    const section = made.step.section;
    if (!parts.length || parts.at(-1).section !== section) parts.push({ section, steps: [] });
    parts.at(-1).steps.push(stepBlock(made));
  }
  const about = { knobs: song.knobs, title: song.title, stamp: song.stamp };
  return page({ type: "song", fields: { NAME: song.title }, data: JSON.stringify(about) },
    ...parts.flatMap(({ section, steps }) => (section === undefined ? steps : [{ type: "part", fields: { NAME: section }, data: section, ...inside(steps) }])));
}

// Folders and cards, to look through: nothing here runs.
const show = (type, colour, top = false) => {
  Blockly.Blocks[type] = {
    init() { this.setColour(colour); if (!top) { this.setPreviousStatement(true); this.setNextStatement(true); } },
    saveExtraState() { return this.made; },
    loadExtraState(made) {
      this.made = made;
      const row = this.appendDummyInput().appendField(label(made.text));
      if (made.open) row.appendField(new Blockly.FieldImage("data:image/svg+xml," + encodeURIComponent('<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="white" d="M4 4h6l2 3h8v13H4z"/></svg>'), 22, 22, "open this", () => (made.open.endsWith(".md") ? openOne("card", made.open) : openFolder(made.open))));
      if (made.holds) this.appendStatementInput("DO");
      this.setTooltip(made.text || "");
    },
  };
};
show("folder_open", 45, true);
show("folder", 45);
show("card", 170);
show("card_part", 20);
show("card_line", 290);
const shown = (type, text, list = [], more = {}) => ({ type, extraState: { text, holds: list.length > 0, ...more }, ...inside(list) });
const cardLines = (lines) => lines.map((l) => shown("card_line", `${l.label} ${l.text}`.trim()));
function folderState(f) {
  const up = f.path.includes("/") ? f.path.slice(0, f.path.lastIndexOf("/")) : ".";
  return page(
    shown("folder_open", f.path === "." ? "GOPOD" : f.path, [
      ...(f.path === "." ? [] : [shown("folder", "up: " + (up === "." ? "GOPOD" : up), [], { open: up })]),
      ...f.folders.map((d) => shown("folder", d.name + (d.summary ? " - " + d.summary : ""), [], { open: d.path })),
      ...f.cards.map((c) => ({ ...shown("card", `${c.title} (${c.file})`, [...(c.game ? [shown("card_line", c.game)] : []), ...cardLines(c.head), ...c.sections.map((s) => shown("card_part", s.name, cardLines(s.lines)))], { open: c.path }), collapsed: true })),
      ...f.files.map((name) => shown("card_line", name)),
    ]));
}

// A card or a settings group, to change and save. Each block keeps what it was made from (made), and its field says what it is now.
const change = (type, colour, { top, holds, kind, next, fixed }) => {
  Blockly.Blocks[type] = {
    init() {
      this.setColour(colour); this.made = {};
      if (!top) { this.setPreviousStatement(true, kind); this.setNextStatement(true, next || kind); }
      this.fill({ label: `new ${type === "line_part" ? "part" : type}`, text: "" });
    },
    fill(made) {
      this.made = made;
      if (this.getInput("ROW")) this.removeInput("ROW");
      const row = this.appendDummyInput("ROW"), value = made.text;
      if (made.label) row.appendField(label(made.label));
      if (made.about) this.setTooltip(made.about);
      if (value !== undefined) row.appendField(typeof value === "number" ? new Blockly.FieldNumber(value) : typeof value === "boolean" ? new Blockly.FieldCheckbox(value) : typed(value), "TEXT");
      if (holds && !this.getInput("DO")) this.appendStatementInput("DO").setCheck(holds);
      if (holds) this.moveInputBefore("ROW", "DO");
      if (fixed) { this.setDeletable(false); this.setMovable(false); }
    },
    says() { const now = this.getFieldValue("TEXT"); return typeof this.made.text === "boolean" ? now === "TRUE" : now; },
    saveExtraState() { return this.made.text === undefined ? this.made : { ...this.made, text: this.says() }; },
    loadExtraState(made) { this.fill(made); },
  };
};
change("card_open", 170, { top: true, holds: ["line", "line_part"], fixed: true });
change("line", 290, { kind: "line", next: ["line", "line_part"] });
change("line_part", 20, { holds: ["line"], kind: "line_part" });
change("setting_open", 45, { top: true, holds: ["setting"], fixed: true });
change("setting", 290, { kind: "setting", fixed: true });
change("setting_group", 20, { kind: "setting", holds: ["setting"], fixed: true });
change("setting_list", 170, { kind: "setting", holds: ["item"], fixed: true });
change("item", 290, { kind: "item" });
const made = (type, extraState, list = []) => ({ type, extraState, ...inside(list) });
const kids = (block) => { const out = []; for (let b = block.getInputTargetBlock("DO"); b; b = b.getNextBlock()) out.push(b); return out; };

const cardState = (c) => page(made("card_open", { n: c.title_n, label: c.file, text: c.title, path: c.path, stamp: c.stamp },
  [...c.head.map((l) => made("line", l)), ...c.sections.map((s) => made("line_part", { n: s.n, text: s.name }, s.lines.map((l) => made("line", l))))]));
const isText = (v) => Array.isArray(v) && v.every((x) => typeof x === "string");
const isNote = (key) => key.startsWith("_") || key.endsWith("about");
function settingState(s) {
  const rows = (value, path) => Object.entries(value).filter(([key]) => !isNote(key)).map(([key, v]) => {
    const at = [...path, key], more = { path: at, label: Array.isArray(value) ? `${+key + 1}.` : plain(key) };
    if (isText(v)) return made("setting_list", { ...more, was: v }, v.map((text) => made("item", { text })));
    if (v && typeof v === "object") return made("setting_group", more, rows(v, at));
    return made("setting", { ...more, was: v, ...(v === null ? { label: more.label + ": kept as it is" } : { text: v }) });
  });
  const value = typeof s.value === "object" && !isText(s.value) ? s.value : null;
  return page(made("setting_open", { label: `${plain(s.name)} (${s.about})`, name: s.name }, value ? rows(value, []) : [isText(s.value)
    ? made("setting_list", { path: [], label: plain(s.name), was: s.value }, s.value.map((text) => made("item", { text })))
    : made("setting", { path: [], label: plain(s.name), was: s.value, text: s.value })]));
}

// What's on the page, as Save sends it: a card's lines in order, or a settings group's changed values. Null: not one of these.
function toSave(workspace) {
  const top = workspace.getTopBlocks(true).find((b) => ["card_open", "setting_open"].includes(b.type));
  if (!top) return null;
  if (top.type === "card_open") {
    const line = (b, more) => ({ ...(b.made.n !== undefined && { n: b.made.n }), text: b.says(), ...more });
    const lines = (block) => kids(block).flatMap((b) => (b.type === "line_part" ? [line(b, { part: true }), ...lines(b)] : [line(b)]));
    return { kind: "card", name: top.made.path, path: top.made.path, stamp: top.made.stamp, lines: [...(top.made.n === undefined ? [] : [line(top)]),
      ...lines(top)] };
  }
  const changes = [], walk = (b) => {
    if (b.type === "setting_group") return kids(b).forEach(walk);
    const now = b.type === "setting_list" ? kids(b).map((i) => i.says()) : b.made.text === undefined ? b.made.was : b.says();
    if (JSON.stringify(now) !== JSON.stringify(b.made.was)) changes.push({ path: b.made.path, was: b.made.was, now });
  };
  kids(top).forEach(walk);
  return { kind: "setting", name: top.made.name, changes };
}
