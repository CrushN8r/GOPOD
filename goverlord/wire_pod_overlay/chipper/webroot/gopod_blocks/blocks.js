// The robots and what each can do, from their cards (personas.js). A command goes to all robots, or to one: each
// that can does it, no match - next robot (robot_commands_001.py). A block with * isn't in the song player yet.
const can = (what) => [["all robots", "all_robots"], ...ROBOTS.filter((r) => r.can.includes(what)).map((r) => [r.name, r.key])];
const BROBOTS = ROBOTS.filter((r) => r.body === "Vector").map((r) => [r.name, r.key]);
// Anyone with a voice can speak: a guard on his Scout, an intern on their Cozmo, the rest from the chat page (the Brobots have their own block).
const SPEAKERS = PERSONAS.filter((p) => p.crew !== "brobots").map((p) => [p.name, p.call]);
// GOPOD's own step names: <who>_<what>_<number>
const WHO = { brobot_1: "host", brobot_2: "brat", cozmo_1: "spot3", cozmo_2: "spot4", scout_1: "scout1", scout_2: "scout2", all_robots: "robots" };
const WHAT = { say_turn: "say", night_vision: "nightvision" };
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
    const rows = { NICK: p.nickname, JOB: p.job, CREW: p.crew, BODY: p.robot, VOICE: p.voice, CAN: p.can.join(", "), SESSIONS: p.sessions.join(", ") || "(to come)" };
    for (const [field, value] of Object.entries(rows)) this.setFieldValue(value, field);
    this.setTooltip(p.summary);
  };
  this.getField("WHO").setValidator((id) => { fill(id); return id; });
  fill(this.getFieldValue("WHO"));
});
const row = (name) => ({ type: "field_label", name, text: "" });

const link = { previousStatement: null, nextStatement: null };
const robot = (options) => ({ type: "field_dropdown", name: "ROBOT", options });
const times = { type: "field_number", name: "N", value: 1, min: 1, max: 10, precision: 1 };
const side = { type: "field_dropdown", name: "SIDE", options: [["left", "left"], ["right", "right"]] };
const words = (text) => ({ type: "field_input", name: "TEXT", text });
const holds = { type: "input_statement", name: "DO" };

Blockly.defineBlocksWithJsonArray([
  { type: "song", message0: "song %1", args0: [{ type: "field_input", name: "NAME", text: "my song" }], nextStatement: null, colour: 45 },
  { type: "part", message0: "part: %1", args0: [{ type: "field_input", name: "NAME", text: "my part" }], message1: "%1", args1: [holds], ...link, colour: 20 },
  { type: "persona", extensions: ["persona_card"], ...link, colour: 170, message0: "persona %1",
    args0: [{ type: "field_dropdown", name: "WHO", options: PERSONAS.map((p) => [p.name, p.id]) }],
    message1: "nickname: %1", args1: [row("NICK")], message2: "job: %1", args2: [row("JOB")], message3: "crew: %1", args3: [row("CREW")],
    message4: "body: %1", args4: [row("BODY")], message5: "voice: %1", args5: [row("VOICE")], message6: "can: %1", args6: [row("CAN")],
    message7: "sessions: %1", args7: [row("SESSIONS")] },
  { type: "together", message0: "at the same time", message1: "%1", args1: [holds], ...link, colour: 20 },
  { type: "wake", message0: "wake both Brobots", ...link, colour: 45 },
  { type: "wake_all", message0: "wake all the robots (Brobots and Cozmos)", ...link, colour: 45 },
  { type: "reboot", message0: "reboot both Brobots, wait till both are back", ...link, colour: 45 },
  { type: "cubewave", message0: "the Cozmo cubes wave %1 rounds", args0: [{ type: "field_number", name: "ROUNDS", value: 2, min: 1, max: 10, precision: 1 }], ...link, colour: 45 },
  { type: "arm_cue", message0: "%1 arm lift %2 times", args0: [robot(can("arm lift")), times], ...link, colour: 210 },
  { type: "nod", message0: "%1 nod %2 times", args0: [robot(can("nod")), times], ...link, colour: 210 },
  { type: "animation", message0: "%1 plays %2 for %3 seconds", args0: [robot(can("animation")), { type: "field_dropdown", name: "ANIMATION", options: ANIMATIONS.map((a) => [a.replace(/([A-Z])/g, " $1").toLowerCase(), a]) }, { type: "field_number", name: "S", value: 2.5, min: 0.5, max: 30 }], ...link, colour: 210 },
  { type: "swivel", message0: "%1 swivel %2 %3 degrees", args0: [robot(can("swivel")), side, { type: "field_number", name: "N", value: 90, min: 10, max: 360 }], ...link, colour: 210 },
  { type: "sideways", message0: "%1 move sideways %2 %3 cm, facing front", args0: [robot(can("sideways")), side, { type: "field_number", name: "N", value: 10, min: 1, max: 30 }], ...link, colour: 210 },
  { type: "forward", message0: "%1 move %2 %3 cm", args0: [robot(can("forward")), { type: "field_dropdown", name: "WAY", options: [["forward", "forward"], ["back", "back"]] }, { type: "field_number", name: "N", value: 10, min: 1, max: 100 }], ...link, colour: 210 },
  { type: "stop", message0: "%1 stop", args0: [robot(can("stop"))], ...link, colour: 210 },
  { type: "night_vision", message0: "%1 night vision %2", args0: [robot(can("night vision")), { type: "field_dropdown", name: "SETTING", options: [["on", "on"], ["off", "off"], ["by itself", "auto"]] }], ...link, colour: 210 },
  { type: "distance", message0: "%1 waits until something is %2 cm ahead, up to %3 seconds", args0: [robot(can("distance")), { type: "field_number", name: "N", value: 30, min: 5, max: 200 }, { type: "field_number", name: "S", value: 10, min: 1, max: 55 }], ...link, colour: 160, tooltip: "its distance sensor: the song goes on when something is that close, or when the time is up" },
  { type: "sees", message0: "%1 waits until its AI sees %2, up to %3 seconds", args0: [robot(can("sees")), { type: "field_dropdown", name: "WHAT", options: [["a person", "person"], ["a cat", "cat"], ["a dog", "dog"], ["anything", "anything"]] }, { type: "field_number", name: "S", value: 10, min: 1, max: 55 }], ...link, colour: 160, tooltip: "its own AI (its detection on): the song goes on when it sees it, or when the time is up" },
  { type: "wave", message0: "wave call: %1 down the line and back", args0: [{ type: "field_dropdown", name: "MOVE", options: [["nods", "nod"], ["arm lifts", "arm_cue"]] }], ...link, colour: 210 },
  { type: "wait", message0: "wait %1 seconds", args0: [{ type: "field_number", name: "S", value: 1, min: 0, max: 60 }], ...link, colour: 120 },
  { type: "say", message0: "%1 says %2", args0: [robot(BROBOTS), words("Hello!")], ...link, colour: 290 },
  { type: "ready", message0: "both Brobots say %1 cube lights %2", args0: [words("Brobots ready!"), { type: "field_checkbox", name: "CUBE", checked: false }], ...link, colour: 290 },
  { type: "host_say", message0: "%1 says %2", args0: [robot(SPEAKERS), words("Hello!")], ...link, colour: 330 },
  { type: "system_step", message0: "* GOPOD: %1", args0: [{ type: "field_dropdown", name: "WHAT", options: [["close the run at its next safe spot", "close_run"], ["say the score", "score"], ["end the session log", "end_log"]] }], ...link, colour: 45 },
  { type: "keep_delete", message0: "* the recording: wait for keep or delete", message1: "keep %1", args1: [{ type: "input_statement", name: "KEEP" }],
    message2: "delete, or no answer in 10 minutes %1", args2: [{ type: "input_statement", name: "DELETE" }], message3: "nothing recorded %1", args3: [{ type: "input_statement", name: "NOTHING" }], ...link, colour: 20 },
  { type: "cozmo_look", message0: "%1 looks %2 for %3 seconds", args0: [robot(can("look")), { type: "field_dropdown", name: "LOOK", options: LOOKS.map((l) => [l, l]) }, { type: "field_number", name: "S", value: 10, min: 1, max: 60 }], ...link, colour: 330 },
]);

// A stack of blocks -> an ordinary GOPOD song: { knobs, story, notYet }.
function toSong(workspace) {
  const top = workspace.getBlocksByType("song")[0];
  if (!top) return null;
  const name = top.getFieldValue("NAME").trim() || "my song";
  const own = top.data ? JSON.parse(top.data).knobs : {};  // a shelf song's own settings
  const steps = [], cast = [];
  let section = "SONG";
  const add = (note, speaker, more = {}, text = "") => {
    const named = { wake_both: "brobots_wake", wake_all: "robots_all_wake", reboot_both: "brobots_reboot", cubewave: "cozmos_cubewave", pause: "gap", exit: "brobots_exit", brobots_ready_together: "brobots_ready" }[note]
      || (note === "system_line" ? `${more.who === "GOVERLORD" ? "goverlord" : "reporter"}_system` : NOT_YET.includes(note) ? `${speaker}_${note}` : `${WHO[speaker]}_${WHAT[note] || note}`);
    const step_id = `${named}_${String(steps.length + 1).padStart(4, "0")}`;
    steps.push({ step_id, note, speaker, buffer_after: 0, tempo_factor: 0, section, text, ...more });
  };
  const walk = (first) => {
    for (let b = first; b; b = b.getNextBlock()) {
      const who = b.getFieldValue("ROBOT"), text = (b.getFieldValue("TEXT") || "").trim();
      if (b.type === "step") {  // a shelf song's step: as it was, with what its fields say now
        const step = stepOf(b);
        if (section !== "SONG" || step.section !== undefined) step.section = section;
        steps.push({ ...step, text: b.getFieldValue("TEXT") ?? b.made.text, ...(step.sound && { from_song: own.song_id }) });
      } else if (b.type === "shelf_song") steps.push({ step_id: `song_${String(steps.length + 1).padStart(4, "0")}`, note: "sequence", song_id: b.getFieldValue("SONG"), section, text: "" });
      else if (b.type === "persona") cast.push(b.getFieldValue("WHO"));
      else if (b.type === "part") {
        const outer = section;
        const named = b.getFieldValue("NAME").trim();
        section = named === b.data ? b.data : named.toUpperCase() || outer;  // a shelf song's section keeps its own spelling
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
      else if (b.type === "wake_all") add("wake_all", "brobot_1", { settle_seconds: 1.5 });
      else if (b.type === "reboot") add("reboot_both", "brobot_1", { wait_seconds: 300 });
      else if (b.type === "cubewave") add("cubewave", "brobot_1", { rounds: Number(b.getFieldValue("ROUNDS")) });
      else if (b.type === "wait") add("pause", "brobot_1", { pause_seconds: b.getFieldValue("S") });
      else if (b.type === "say") add("say_turn", who, {}, text);
      else if (b.type === "ready") add("brobots_ready_together", "brobot_1", { pronounce: true, buffer_after: 1, ...(b.getFieldValue("CUBE") === "TRUE" && { cube_after_wake: "brobot_2" }) }, text);
      else if (b.type === "cozmo_look") add("look", who, { look: b.getFieldValue("LOOK"), seconds: b.getFieldValue("S") });
      else if (b.type === "animation") add("animation", who, { animation_token: b.getFieldValue("ANIMATION"), hold_seconds: b.getFieldValue("S") });
      else if (b.type === "swivel") add("swivel", who, { degrees: b.getFieldValue("N") * (b.getFieldValue("SIDE") === "left" ? 1 : -1) });
      else if (b.type === "sideways") add("sideways", who, { cm: b.getFieldValue("N") * (b.getFieldValue("SIDE") === "left" ? -1 : 1) });
      else if (b.type === "forward") add("forward", who, { cm: b.getFieldValue("N") * (b.getFieldValue("WAY") === "back" ? -1 : 1) });
      else if (b.type === "stop") add("stop", who);
      else if (b.type === "night_vision") add("night_vision", who, { setting: b.getFieldValue("SETTING") });
      else if (b.type === "distance") add("distance", who, { cm: b.getFieldValue("N"), seconds: b.getFieldValue("S") });
      else if (b.type === "sees") add("sees", who, { what: b.getFieldValue("WHAT"), seconds: b.getFieldValue("S") });
      else if (b.type === "host_say") add("system_line", "brobot_1", { who }, text);
      else if (b.type === "system_step") add("system_step", "goverlord", { what: b.getFieldValue("WHAT") });
      else if (b.type === "keep_delete") add("keep_delete", "goverlord");
      else for (let i = 0; i < b.getFieldValue("N"); i++) add(b.type, who);
    }
  };
  walk(top.getNextBlock());
  if (steps.at(-1)?.note !== "exit" && (own.song_type || "bingo_capture") === "bingo_capture") add("exit", "brobot_1");
  const saves = own.song_id && {  // a shelf song, to save back into GOPOD
    kind: "song", id: own.song_id, stamp: JSON.parse(top.data).stamp, title: name, knobs: { ...own, ...(cast.length && { cast }) },
    steps: steps.map(({ text, ...step }) => ({ step, text })),
  };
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
    knobs: { song_id, song_type: "bingo_capture", story_ref: "story.md", global_tempo: 0, touch_interrupt_off: true, llm_warmup: false, ...own, ...(cast.length && { cast }), steps },
    story: story.join("\n"),
    saves,
    notYet: steps.filter((s) => NOT_YET.includes(s.note)).length,
  };
}
