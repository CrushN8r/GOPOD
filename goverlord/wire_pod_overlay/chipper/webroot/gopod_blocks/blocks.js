// The robots and what each can do (run_golden_song_001.py; a block with * isn't in the song player yet).
const MOVERS = [["Brobot 1", "brobot_1"], ["Brobot 2", "brobot_2"], ["Cozmo 1", "cozmo_1"], ["Cozmo 2", "cozmo_2"]];
const BROBOTS = MOVERS.slice(0, 2), COZMOS = MOVERS.slice(2);
// Anyone with a voice can speak: a guard on his Scout, an intern on their Cozmo, the rest from the chat page (the Brobots have their own block).
const SPEAKERS = PERSONAS.filter((p) => p.crew !== "brobots").map((p) => [p.name, p.call]);
// GOPOD's own step names: <who>_<what>_<number>
const WHO = { brobot_1: "host", brobot_2: "brat", cozmo_1: "spot3", cozmo_2: "spot4" };
const WHAT = { say_turn: "say" };
const NOT_YET = ["system_step", "keep_delete"];
// The wave call's own line, beats and moves (07_wave_call/knobs.json).
const WAVE_LINE = ["brobot_1", "brobot_2", "cozmo_1", "cozmo_2", "cozmo_1", "brobot_2", "brobot_1"];
const WAVE = {
  nod: { beat: 0.4, values: { hold_seconds: 0.18, speed: 4 } },
  arm_cue: { beat: 1.3, values: { cycles: 1, hold_seconds: 0.5, speed: 3 } },
};

// A persona product: pick one, the rest fills in from its card (personas.js).
const personaOf = (id) => PERSONAS.find((p) => p.id === id) || PERSONAS[0];
Blockly.Extensions.register("persona_card", function () {
  const fill = (id) => {
    const p = personaOf(id);
    const rows = { NICK: p.nickname, JOB: p.job, CREW: p.crew, BODY: p.body, VOICE: p.voice, CAN: p.can.join(", "), SESSIONS: p.sessions.join(", ") || "(to come)" };
    for (const [field, value] of Object.entries(rows)) this.setFieldValue(value, field);
    this.setTooltip(p.summary);
  };
  this.getField("WHO").setValidator((id) => { fill(id); return id; });
  fill(this.getFieldValue("WHO"));
});
const label = (name) => ({ type: "field_label", name, text: "" });

const link = { previousStatement: null, nextStatement: null };
const robot = (options) => ({ type: "field_dropdown", name: "ROBOT", options });
const times = { type: "field_number", name: "N", value: 1, min: 1, max: 10, precision: 1 };
const words = (text) => ({ type: "field_input", name: "TEXT", text });
const inside = { type: "input_statement", name: "DO" };

Blockly.defineBlocksWithJsonArray([
  { type: "song", message0: "song %1", args0: [{ type: "field_input", name: "NAME", text: "my song" }], nextStatement: null, colour: 45 },
  { type: "part", message0: "part: %1", args0: [{ type: "field_input", name: "NAME", text: "my part" }], message1: "%1", args1: [inside], ...link, colour: 20 },
  { type: "persona", extensions: ["persona_card"], ...link, colour: 170, message0: "persona %1",
    args0: [{ type: "field_dropdown", name: "WHO", options: PERSONAS.map((p) => [p.name, p.id]) }],
    message1: "nickname: %1", args1: [label("NICK")], message2: "job: %1", args2: [label("JOB")], message3: "crew: %1", args3: [label("CREW")],
    message4: "body: %1", args4: [label("BODY")], message5: "voice: %1", args5: [label("VOICE")], message6: "can: %1", args6: [label("CAN")],
    message7: "sessions: %1", args7: [label("SESSIONS")] },
  { type: "together", message0: "at the same time", message1: "%1", args1: [inside], ...link, colour: 20 },
  { type: "wake", message0: "wake both Brobots", ...link, colour: 45 },
  { type: "arm_cue", message0: "%1 arm lift %2 times", args0: [robot(MOVERS), times], ...link, colour: 210 },
  { type: "nod", message0: "%1 nod %2 times", args0: [robot(MOVERS), times], ...link, colour: 210 },
  { type: "wave", message0: "wave call: %1 down the line and back", args0: [{ type: "field_dropdown", name: "MOVE", options: [["nods", "nod"], ["arm lifts", "arm_cue"]] }], ...link, colour: 210 },
  { type: "wait", message0: "wait %1 seconds", args0: [{ type: "field_number", name: "S", value: 1, min: 0, max: 60 }], ...link, colour: 120 },
  { type: "say", message0: "%1 says %2", args0: [robot(BROBOTS), words("Hello!")], ...link, colour: 290 },
  { type: "ready", message0: "both Brobots say %1 cube lights %2", args0: [words("Brobots ready!"), { type: "field_checkbox", name: "CUBE", checked: false }], ...link, colour: 290 },
  { type: "host_say", message0: "%1 says %2", args0: [robot(SPEAKERS), words("Hello!")], ...link, colour: 330 },
  { type: "system_step", message0: "* GOPOD: %1", args0: [{ type: "field_dropdown", name: "WHAT", options: [["close the run at its next safe spot", "close_run"], ["say the score", "score"], ["end the session log", "end_log"]] }], ...link, colour: 45 },
  { type: "keep_delete", message0: "* the recording: wait for keep or delete", message1: "keep %1", args1: [{ type: "input_statement", name: "KEEP" }],
    message2: "delete, or no answer in 10 minutes %1", args2: [{ type: "input_statement", name: "DELETE" }], message3: "nothing recorded %1", args3: [{ type: "input_statement", name: "NOTHING" }], ...link, colour: 20 },
  { type: "cozmo_look", message0: "%1 looks %2 for %3 seconds", args0: [robot(COZMOS), { type: "field_dropdown", name: "LOOK", options: LOOKS.map((l) => [l, l]) }, { type: "field_number", name: "S", value: 10, min: 1, max: 60 }], ...link, colour: 330 },
]);

// A stack of blocks -> an ordinary GOPOD song: { knobs, story, notYet }.
function toSong(workspace) {
  const top = workspace.getBlocksByType("song")[0];
  if (!top) return null;
  const name = top.getFieldValue("NAME").trim() || "my song";
  const steps = [], cast = [];
  let section = "SONG";
  const add = (note, speaker, more = {}, text = "") => {
    const named = { wake_both: "brobots_wake", pause: "gap", exit: "brobots_exit", brobots_ready_together: "brobots_ready" }[note]
      || (note === "system_line" ? `${more.who === "GOVERLORD" ? "goverlord" : "reporter"}_system` : NOT_YET.includes(note) ? `${speaker}_${note}` : `${WHO[speaker]}_${WHAT[note] || note}`);
    const step_id = `${named}_${String(steps.length + 1).padStart(4, "0")}`;
    steps.push({ step_id, note, speaker, buffer_after: 0, tempo_factor: 0, section, text, ...more });
  };
  const walk = (first) => {
    for (let b = first; b; b = b.getNextBlock()) {
      const who = b.getFieldValue("ROBOT"), text = (b.getFieldValue("TEXT") || "").trim();
      if (b.type === "persona") cast.push(b.getFieldValue("WHO"));
      else if (b.type === "part") {
        const outer = section;
        section = b.getFieldValue("NAME").trim().toUpperCase() || outer;
        walk(b.getInputTargetBlock("DO"));
        section = outer;
      } else if (b.type === "together") {  // each starts with the next; the last one ends the group
        const from = steps.length;
        walk(b.getInputTargetBlock("DO"));
        steps.slice(from, -1).forEach((s) => { s.with_next = true; });
      } else if (b.type === "wave") {
        const { beat, values } = WAVE[b.getFieldValue("MOVE")];
        WAVE_LINE.forEach((spot, i) => {
          const more = i < WAVE_LINE.length - 1 ? { with_next: true } : {};
          add(b.getFieldValue("MOVE"), spot, { ...values, ...more });
          if (more.with_next) add("pause", "brobot_1", { pause_seconds: beat, ...more });
        });
      } else if (b.type === "wake") add("wake_both", "brobot_1", { settle_seconds: 1.5 });
      else if (b.type === "wait") add("pause", "brobot_1", { pause_seconds: b.getFieldValue("S") });
      else if (b.type === "say") add("say_turn", who, {}, text);
      else if (b.type === "ready") add("brobots_ready_together", "brobot_1", { pronounce: true, buffer_after: 1, ...(b.getFieldValue("CUBE") === "TRUE" && { cube_after_wake: "brobot_2" }) }, text);
      else if (b.type === "cozmo_look") add("look", who, { look: b.getFieldValue("LOOK"), seconds: b.getFieldValue("S") });
      else if (b.type === "host_say") add("system_line", "brobot_1", { who }, text);
      else if (b.type === "system_step") add("system_step", "goverlord", { what: b.getFieldValue("WHAT") });
      else if (b.type === "keep_delete") add("keep_delete", "goverlord");
      else for (let i = 0; i < b.getFieldValue("N"); i++) add(b.type, who);
    }
  };
  walk(top.getNextBlock());
  add("exit", "brobot_1");
  const story = [`# ${name}`, ""];
  let last = "";
  for (const s of steps) {
    if (s.section !== last) story.push(`## SECTION: ${s.section}`, "");
    last = s.section;
    story.push(`## STEP ${s.step_id}`, `> TEXT: ${s.text}`.trimEnd(), "");
    delete s.text;
  }
  const song_id = name.toLowerCase().replace(/[^a-z0-9]+/g, "_").replace(/^_|_$/g, "") || "my_song";
  return {
    knobs: { song_id, song_type: "bingo_capture", story_ref: "story.md", global_tempo: 0, touch_interrupt_off: true, llm_warmup: false, ...(cast.length && { cast }), steps },
    story: story.join("\n"),
    notYet: steps.filter((s) => NOT_YET.includes(s.note)).length,
  };
}
