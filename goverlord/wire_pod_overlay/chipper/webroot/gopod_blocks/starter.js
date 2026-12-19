// The songs the page opens with. A block: [type, fields, blocks inside].
const stack = (list) => list.reduceRight((next, [type, fields = {}, inner]) => ({
  type, fields,
  ...(inner && { inputs: Object.fromEntries(Object.entries(Array.isArray(inner) ? { DO: inner } : inner).map(([k, list]) => [k, { block: stack(list) }])) }),
  ...(next && { next: { block: next } }),
}), null);
const song = (...list) => ({ blocks: { languageVersion: 0, blocks: [{ ...stack(list), x: 40, y: 30 }] } });
const says = (who, text) => ["say", { ROBOT: who, TEXT: text }];
const host = (who, text) => ["host_say", { ROBOT: who, TEXT: text }];
const hello = (who) => host(who, `Hello! I am ${PERSONAS.find((p) => p.call === who).name}!`);

// brobots_bait_001: its order, its waits and its two lines.
const baitTurn = (who, text) => [
  ["arm_cue", { ROBOT: who, N: 1 }], ["wait", { S: 10 }],
  ["nod", { ROBOT: who, N: 1 }], ["wait", { S: 10 }], says(who, text),
];
// brobots_awaken: connected, arm test, nod test - each robot's own turn, the line before its move.
const awaken = (who, name) => [
  says(who, `${name} connected. Loading next test.`),
  says(who, "Testing my arm."), ["arm_cue", { ROBOT: who, N: 1 }],
  says(who, "Testing my head nods."), ["nod", { ROBOT: who, N: 1 }],
];

const cast = (...ids) => ids.map((id) => ["persona", { WHO: id }]);

const SONGS = {
  "Persona products": song(["song", { NAME: "persona products" }], ["part", { NAME: "Cast" }, cast(...PERSONAS.map((p) => p.id))]),
  "GOPOD opener": song(
    ["song", { NAME: "GOPOD opener" }],
    ["part", { NAME: "Wake" }, [["wake"]]],
    ["part", { NAME: "Hosts" }, [
      host("CHALK", "Okay Zoomy! We're about to go live! Our CRUSHN8R Crew is ready. Grab the mic or grab the umbrella, I don't care which, just don't drop either one."),
      host("PLAYHEAD", "Chalkra, I've got the mic AND the umbrella. I'm doing both jobs. I am a professional."),
      host("CHALK", "Good. You're doing one job. I'm doing the other job. That's the whole system. That's why it works."),
      host("PLAYHEAD", "Correct. The system works. Two hosts, one mission: get you people hyped before two Brobots who used to be considered trash have an actual conversation."),
      host("CHALK", "Rescued. The word is rescued."),
      host("PLAYHEAD", "Okay. The word is rescued. The point is, something is being prepared right now, live, as we speak. And we are going to be here, to make it feel like an epic event, because it is truly an event of a lifetime."),
      host("CHALK", "And it's our job to make it happen. Zoomy, I'm so excited. Wait. Feel that. Do you feel that?"),
      host("PLAYHEAD", "Chalkra. My hands are full. I am a professional."),
      host("CHALK", "That is not nerves. That is anticipation."),
    ]],
    ["part", { NAME: "Security check in" }, [hello("INTEL 404 PNFH"), hello("INTEL 404 PNFT")]],
    ["part", { NAME: "Interns check in" }, [
      ["cozmo_look", { ROBOT: "cozmo_1", LOOK: "happy", S: 10 }], hello("GIT REPO"),
      ["cozmo_look", { ROBOT: "cozmo_2", LOOK: "happy", S: 10 }], hello("CACHE PYC"),
    ]],
    ["part", { NAME: "Brobots awaken" }, [...awaken("brobot_1", "Brobot 1"), ...awaken("brobot_2", "Brobot 2")]],
    ["part", { NAME: "Wave call" }, [["wave", { MOVE: "nod" }], ["wait", { S: 1 }], ["wave", { MOVE: "arm_cue" }]]],
    ["part", { NAME: "Rapid fire" }, [["together", {}, [
      says("brobot_1", 'starting now," ",what?," ",what?," ",what do you mean what?," "," "," ",what do you mean what?," "," "," ".'),
      says("brobot_2", 'starting now," "," "," ",what?," ",what?," "," "," ",what do you mean what?," "," "," ",what do you mean what?.'),
    ]]]],
    ["part", { NAME: "Brobots ready" }, [
      ["arm_cue", { ROBOT: "brobot_1", N: 1 }], ["arm_cue", { ROBOT: "brobot_2", N: 1 }],
      ["together", {}, [["nod", { ROBOT: "brobot_1", N: 1 }], ["nod", { ROBOT: "brobot_2", N: 1 }]]],
      ["ready", { TEXT: "Brobots Ready! Did someone say GOPOD Yourself?", CUBE: true }],
    ]],
  ),
  // "thanks brobots", "thx bros": GOPOD's own ending, in its order (gopodThanksEnding; words: preshow.md, goverlord-system.md).
  "Thx bros (closing)": song(
    ["song", { NAME: "thx bros" }],
    ["part", { NAME: "Close the run" }, [["system_step", { WHAT: "close_run" }], ["system_step", { WHAT: "score" }]]],
    ["part", { NAME: "Reporters' closing" }, [
      host("PLAYHEAD", "It's going to be great. Go on and GOPOD Yourself. Find out what it's all about."),
      host("CHALK", "Great run. Mics are down."),
      host("PLAYHEAD", "Umbrella's down. Umbrella was never really necessary, there was never any rain."),
      host("CHALK", "The umbrella represents preparedness. Show is over."),
      host("PLAYHEAD", "Signing off."),
    ]],
    ["part", { NAME: "Sign-off" }, [
      host("PIP", "Is this where I ask for an email?"),
      host("DOC", "Pip!"),
      host("DOC", "{take} Boom! Done! Class Dismissed!"),
    ]],
    ["part", { NAME: "The recording" }, [
      host("GOVERLORD", "Session over. Keep the session recording, or delete the session recording?"),
      ["keep_delete", {}, {
        KEEP: [host("GOVERLORD", "Session recording kept. You’re welcome.")],
        DELETE: [host("GOVERLORD", "Session recording deleted. You’re welcome.")],
        NOTHING: [host("GOVERLORD", "Nothing recorded. You’re welcome.")],
      }],
    ]],
    ["part", { NAME: "Good night" }, [
      ["cozmo_look", { ROBOT: "cozmo_1", LOOK: "sleepy", S: 10 }], ["cozmo_look", { ROBOT: "cozmo_2", LOOK: "sleepy", S: 10 }],
      ["system_step", { WHAT: "end_log" }],
    ]],
  ),
  "Brobots bait 001": song(
    ["song", { NAME: "brobots bait 001" }], ["wake"],
    ...baitTurn("brobot_1", "Brobot 1 Ready! Did someone say GOPOD Yourself?"),
    ...baitTurn("brobot_2", "Brobot 2 Ready! Did someone say GOPOD Yourself?"),
  ),
};
const STARTER_STATE = SONGS["GOPOD opener"];
