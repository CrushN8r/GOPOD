// The repo as blocks, made from what's in it now (repo.js, blocks_repo_001.py): every song on the shelf, every folder
// and card. A step, a song, a folder or a card added to the repo is here the next time the page opens.

// A song's step as a block, built from the step itself: each of its settings is a field to change; what has no field
// (a list, a group of settings) is kept as it is.
const KEPT = ["step_id", "note", "speaker", "section"];
const plain = (name) => name.replace(/_/g, " ");
Blockly.Blocks.step = {
  init() { this.setColour(210); this.setPreviousStatement(true); this.setNextStatement(true); this.made = { step: {}, text: "" }; },
  saveExtraState() { return { step: stepOf(this), text: this.getFieldValue("TEXT") ?? this.made.text }; },
  loadExtraState(made) {
    this.made = made;
    const { step, text } = made;
    const top = this.appendDummyInput().appendField(`${step.speaker ? plain(step.speaker) + ": " : ""}${plain(step.note || "step")}`);
    if (text) top.appendField(new Blockly.FieldTextInput(text), "TEXT");
    for (const [key, value] of Object.entries(step)) {
      if (KEPT.includes(key) || key.startsWith("_") || key.endsWith("about")) continue;
      const field = typeof value === "number" ? new Blockly.FieldNumber(value) : typeof value === "boolean" ? new Blockly.FieldCheckbox(value)
        : typeof value === "string" ? new Blockly.FieldTextInput(value) : null;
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
  const about = { knobs: song.knobs, title: song.title };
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
      if (made.open) row.appendField(new Blockly.FieldImage("data:image/svg+xml," + encodeURIComponent('<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="white" d="M4 4h6l2 3h8v13H4z"/></svg>'), 22, 22, "open this folder", () => openFolder(made.open)));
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
const cardLines = (lines) => lines.map((l) => shown("card_line", l));
function folderState(f) {
  const up = f.path.includes("/") ? f.path.slice(0, f.path.lastIndexOf("/")) : ".";
  return page(
    shown("folder_open", f.path === "." ? "GOPOD" : f.path, [
      ...(f.path === "." ? [] : [shown("folder", "up: " + (up === "." ? "GOPOD" : up), [], { open: up })]),
      ...f.folders.map((d) => shown("folder", d.name + (d.summary ? " - " + d.summary : ""), [], { open: d.path })),
      ...f.cards.map((c) => ({ ...shown("card", `${c.title} (${c.file})`, [...cardLines(c.head), ...c.sections.map((s) => shown("card_part", s.name, cardLines(s.lines)))]), collapsed: true })),
      ...f.files.map((name) => shown("card_line", name)),
    ]));
}
