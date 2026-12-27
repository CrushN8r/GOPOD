# Speech rules
- **words:** speech rules, pronunciation, robot speech, song speech
- **ask:** How do the Brobots say GOPOD's names?
- **summary:** Two data blocks the code reads: how the robots say GOPOD's names, and how a song's line is cleaned and spoken.
---

- `SPEECH_PRONUNCIATION_REGISTRY_001`: how the robots say GOPOD's names (GOPOD -> "Gowp-awd").
  Read by the Brobots chat (`gopod_pronunciation.go`) and the song engine.
- `SONG_SPEECH_RULES_001`: how the song engine cleans and speaks a line, and the robot moves it may use
  (`goverlord/runtime/songs/tools/run_section1_full_live_001.py`).

```json SONG_SPEECH_RULES_001
{
  "rules_id": "SONG_SPEECH_RULES_001",
  "turn_voice_engine": "robot_tts",
  "voice_engines": {
    "robot_tts": {
      "readiness": "ready",
      "wired_for": [
        "song_turns"
      ],
      "destination": "robot_speaker",
      "voice": null,
      "invocation": {
        "kind": "wirepod_say_text",
        "endpoint": "/api-sdk/say_text"
      }
    }
  },
  "speech_cleanup_rules": {
    "prompt_label_prefixes": [
      "VISIBLE LINE",
      "REVEAL IN RESPONSE",
      "VALUE TARGET"
    ],
    "spoken_label_prefixes": [
      "actionParameter",
      "spoken thought"
    ],
    "drop_bracketed_labels": [
      "GOPOD Brobot 1",
      "GOPOD Brobot 2",
      "Section Close"
    ],
    "invisible_space_codepoints": [
      "00A0",
      "1680",
      "180E",
      "2000-200D",
      "202F",
      "205F",
      "2060",
      "3000",
      "FEFF"
    ],
    "emoji_codepoint_ranges": [
      "2600-27BF",
      "2190-21FF",
      "2B00-2BFF",
      "FE0F-FE0F",
      "1F300-10FFFF"
    ],
    "markdown_chars": "*_`#>[]{}|",
    "ellipsis_tokens": [
      "..."
    ]
  },
  "trigger_phrase_punctuation_soften": [
    "GOPOD Yourself",
    "Gowp-awd Yourself"
  ],
  "inline_emphasis_punctuation_rule": {
    "enabled": true,
    "sentence_break_next_pattern": "^[A-Z0-9]",
    "drop_punctuation_before_lowercase_continuation": true
  },
  "speaker_visual_cue": {
    "enabled": true,
    "endpoint": "/api-sdk/move_lift",
    "sequence": [
      {
        "speed": 2,
        "hold_seconds": 0.25
      },
      {
        "speed": 0,
        "hold_seconds": 0.5
      },
      {
        "speed": -2,
        "hold_seconds": 0.25
      },
      {
        "speed": 0,
        "hold_seconds": 0.5
      }
    ]
  },
  "animation_mode": "fire_and_forget",
  "animation_lane": {
    "vocab_source": "animation_vocab.json - single source of truth for tokens + aliases, not duplicated here. See action_parameters()/animation_aliases().",
    "carrier": "say_text",
    "default_mode": "fire_and_forget",
    "modes": {
      "fire_and_forget": {
        "wire_command": "playAnimationWI",
        "readiness": "ready"
      },
      "blocking": {
        "wire_command": "playAnimation",
        "readiness": "ready"
      }
    }
  },
  "movements": {
    "lift": {
      "endpoint": "/api-sdk/move_lift",
      "readiness": "ready",
      "wired_for": [
        "speaker_visual_cue"
      ]
    },
    "head": {
      "endpoint": "/api-sdk/move_head",
      "readiness": "ready",
      "wired_for": []
    },
    "wheels": {
      "endpoint": "/api-sdk/move_wheels",
      "readiness": "not_ready",
      "readiness_reason": "Real, wired Wire-Pod endpoint (confirmed reading server.go) - zero callers anywhere in GOPOD, confirmed by search. No hold/stop convention exists for it because nothing has ever calibrated one; the 0.25s/0.35s/1.2s/2.5s durations used elsewhere are lift/animation-specific guesses that don't transfer to a drive axis.",
      "wired_for": []
    }
  },
  "generation_defaults": {
    "default_action_parameter": "thinking"
  }
}
```

```json SPEECH_PRONUNCIATION_REGISTRY_001
{
  "registry_id": "SPEECH_PRONUNCIATION_REGISTRY_001",
  "status": "CURRENT_RUNTIME_REGISTRY",
  "display_rule": "Display output keeps canonical labels such as GOPOD and CRUSHN8R.",
  "spoken_rule": "Spoken output may use phonetic forms after action syntax is separated from speakable text.",
  "content_notice": ["CONTENT NOTICE (18+)", "This list contains profane and vulgar words, each paired with the substitute word GOPOD's robots speak in its place. It is published for transparency about how robot speech is filtered, and is intended for adults (18+).", "These substitutions are the project's own good-faith approach to keeping robot speech suitable for a general audience. They have not been reviewed by a qualified professional, such as a content-standards, child-safety or legal reviewer. The project considers them sufficient for their stated purpose, while recognising that a professional may take a different view. If such a professional raises a specific, substantive concern, this list will be reviewed and revised on that basis."],
  "pronunciation_entries": [
    {"from": "memester", "to": "meem-stir"},
    {"from": "Git Repo", "to": "Git Ree-poe"},
    {"from": "PYC", "to": "pee-why-see"},
    {"from": "GOPOD", "to": "Gowp-awd"},
    {"from": "shareable", "to": "share-abble"},
    {"from": "niche", "to": "neesh"},
    {"from": "lifetime", "to": "life-time"},
    {"from": "Brotime", "to": "Bro-time"},
    {"from": "MAth", "to": "math"},
    {"from": "live stream", "to": "lyve stream"},
    {"from": "livestreams", "to": "lyve-streams"},
    {"from": "livestream", "to": "lyve-stream"},
    {"from": "go live", "to": "go lyve"},
    {"from": "going live", "to": "going lyve"},
    {"from": "live hosts", "to": "lyve hosts"},
    {"from": "live host", "to": "lyve host"},
    {"from": "live show", "to": "lyve show"},
    {"from": "live session", "to": "lyve session"},
    {"from": "live chat", "to": "lyve chat"},
    {"from": "live performance", "to": "lyve performance"},
    {"from": "live and local", "to": "lyve and local"},
    {"from": "Bingo Live", "to": "Bingo Lyve"},
    {"from": "Live Hosting", "to": "Lyve Hosting"},
    {"from": "merch", "to": "mirch"},
    {"from": "BBQ's", "to": "barbeques"},
    {"from": "BBQs", "to": "barbeques"},
    {"from": "BBQ", "to": "barbeque"},
    {"from": "chocolate-y", "to": "chocolate-ee"},
    {"from": "Chocolateric", "to": "chalk-o-latteric"},
    {"from": "choco", "to": "chalk-o-", "word_start": true, "except": ["chocolate", "chocolates", "chocolatey", "chocolaty", "chocoholic", "chocoholics"]},
    {"from": "math", "to": "madth"},
    {"from": "bruh", "to": "brugh"},
    {"from": "moron", "to": "more-on"},
    {"from": "morons", "to": "more-ons"},
    {"from": "DJ", "to": "dee-jay", "match_case": true},
    {"from": "MC", "to": "emm-see", "match_case": true},
    {"from": "AM", "to": "ay-emm", "match_case": true},
    {"from": "PM", "to": "pee-emm", "match_case": true},
    {"from": "doin'", "to": "dewin"},
    {"from": "goin'", "to": "gowin"},
    {"from": "vibin'", "to": "vye-bin"},
    {"from": "drama", "to": "draw-ma"},
    {"from": "Gomads", "to": "Gohm-adds"},
    {"from": "Gomad", "to": "Gohm-add"},
    {"from": "pumpin'", "to": "pum-pin"},
    {"from": "pumpin", "to": "pum-pin"},
    {"from": "jumpin'", "to": "jum-pin"},
    {"from": "jumpin", "to": "jum-pin"},
    {"from": "Doctrine Barfallonyou Spewer", "to": "Doctrine Bar-fahlonyoo, Spew-er"},
    {"from": "Barfallonyou", "to": "Bar-fahlonyoo"},
    {"from": "LED's", "to": "ellee-deez", "match_case": true},
    {"from": "LEDs", "to": "ellee-deez", "match_case": true},
    {"from": "LED", "to": "ellee-dee", "match_case": true},
    {"from": "4:20", "to": "four-twenty"},
    {"from": "partygoer", "to": "party-goer"},
    {"from": "partygoers", "to": "party-goers"},
    {"from": "robot-glam", "to": "robot-glahm"},
    {"from": "multichat", "to": "multi-chat"},
    {"from": "B-1", "to": "B 1"},
    {"from": "I-9", "to": "I 9"},
    {"from": "I-16", "to": "I 16"},
    {"from": "I-30", "to": "I 30"},
    {"from": "O-0", "to": "O 0"},
    {"from": "O-zero", "to": "O zero"},
    {"from": "Haha", "to": "Ha-ha"},
    {"from": "Hiya", "to": "Hi-ya"},
    {"from": "leans", "to": "leens"},
    {"from": "Bro! Bot", "to": "brobot"},
    {"from": "Bro! Bots", "to": "brobot"},
    {"from": "GTA", "to": "jee-tee-ay"},
    {"from": "DocBS", "to": "Doc-B-S"},
    {"from": "PipTA", "to": "Pip-T-A"},
    {"from": "C1000", "to": "see-one-thousand"},
    {"from": "Pinterest", "to": "pin-trest"},
    {"from": "CRUSHN8R", "to": "Crush-Ehnaydir"},
    {"from": "Goverlord", "to": "Guhverlord"},
    {"from": "CrushN8r", "to": "Crush-Ehnaydir"},
    {"from": "A.I.", "to": "AY-EYE"},
    {"from": "A.I", "to": "AY-EYE"},
    {"from": "A I", "to": "AY-EYE"},
    {"from": "AI", "to": "AY-EYE"},
    {"from": "OG", "to": "Owjee"},
    {"from": "Aha", "to": "Ah,ha"},
    {"from": "A-ha", "to": "Ah,ha"},
    {"from": "SpaceX", "to": "Space-X"},
    {"from": "Ta-da", "to": "Ta-dah"},
    {"from": "Tada", "to": "Ta-dah"},
    {"from": "flexin'", "to": "flex-in"},
    {"from": "flexin", "to": "flex-in"},
    {"from": "doin'", "to": "dew-in"},
    {"from": "doin", "to": "dew-in"},
    {"from": "shinin'", "to": "shynin"},
    {"from": "shinin", "to": "shynin"},
    {"from": "tastic", "to": "tass-stick"},
    {"from": "convert", "to": "cunv-irt"},
    {"from": "cdot", "to": "times"},
    {"from": "Boo-Ya", "to": "Boo-Ya, Hawk, Too-Ya"},
    {"from": "Boo-Yaa", "to": "Boo-Ya, Hawk, Too-Ya"},
    {"from": "f*ck*ng", "vowels": "ui", "to": "bleeping", "strike": true},
    {"from": "f*ck*d", "vowels": "ue", "to": "bleeped", "strike": true},
    {"from": "f*ck*r", "vowels": "ue", "to": "bleeper", "strike": true},
    {"from": "f*ck", "vowels": "u", "to": "bleep", "strike": true},
    {"from": "b*tch*s", "vowels": "ie", "to": "glitches", "strike": true},
    {"from": "b*tch", "vowels": "i", "to": "glitch", "strike": true},
    {"from": "sh*t", "vowels": "i", "to": "bits", "strike": true},
    {"from": "p*ss*s", "vowels": "ie", "to": "fizzes", "strike": true},
    {"from": "p*ss", "vowels": "i", "to": "fizz", "strike": true},
    {"from": "c*nt", "vowels": "u", "to": "dirty static discharge", "strike": true},
    {"from": "b*st*rd", "vowels": "aa", "to": "blaster", "strike": true},
    {"from": "c*ck", "vowels": "o", "to": "clock", "strike": true},
    {"from": "m*th*rf*ck*r", "vowels": "oeue", "to": "motherbleeper", "strike": true},
    {"from": "m*th*rf*ck*ng", "vowels": "oeui", "to": "motherbleeping", "strike": true},
    {"from": "f*ck*n'", "to": "bleepin'", "strike": true},
    {"from": "f*ck*n", "vowels": "ui", "to": "bleepin", "strike": true},
    {"from": "f*cks", "vowels": "u", "to": "bleeps", "strike": true},
    {"from": "f*ck*p", "vowels": "uu", "to": "bleepup", "strike": true},
    {"from": "f*ck*ps", "vowels": "uu", "to": "bleepups", "strike": true},
    {"from": "b*llsh*t", "vowels": "ui", "to": "bull bits", "strike": true},
    {"from": "b*llsh*tt*ng", "vowels": "uii", "to": "bull bitting", "strike": true},
    {"from": "dipshit", "to": "dip bits", "strike": true},
    {"from": "sh*tty", "vowels": "i", "to": "bitsy", "strike": true},
    {"from": "sh*ts", "vowels": "i", "to": "bits", "strike": true},
    {"from": "sh*tt*ng", "vowels": "ii", "to": "bitting", "strike": true},
    {"from": "p*ss*d", "vowels": "ie", "to": "fizzed", "strike": true},
    {"from": "p*ss*ng", "vowels": "ii", "to": "fizzing", "strike": true},
    {"from": "b*tch*ng", "vowels": "ii", "to": "glitching", "strike": true},
    {"from": "b*tchy", "vowels": "i", "to": "glitchy", "strike": true},
    {"from": "c*nts", "vowels": "u", "to": "dirty static discharges", "strike": true},
    {"from": "b*st*rds", "vowels": "aa", "to": "blasters", "strike": true},
    {"from": "c*cks", "vowels": "o", "to": "clocks", "strike": true},
    {"from": "goofballs", "to": "goof-balls"},
    {"from": "goofball", "to": "goof-ball"},
    {"from": "goofiness", "to": "goofy-ness"},
    {"from": "cliché", "to": "clee-shay"},
    {"from": "cliche", "to": "clee-shay"},
    {"from": "snark", "to": "snahrk"},
    {"from": "ya'll", "to": "ya-all"},
    {"from": "y'all", "to": "ya-all"},
    {"from": "ya’ll", "to": "ya-all"},
    {"from": "y’all", "to": "ya-all"},
    {"from": "oil", "to": "oyel"},
    {"from": "earbuds", "to": "ear-buds"},
    {"from": "earbud", "to": "ear-bud"},
    {"from": "chatbots", "to": "chat-bots"},
    {"from": "chatbot", "to": "chat-bot"},
    {"from": "fam", "to": "fahm"},
    {"from": "sec", "to": "seck"},
    {"from": "crushn8r.ca", "to": "Crush-Ehnaydir-dotseeay"},
    {"from": "@crushn8r", "to": "at Crush-Ehnaydir"},
    {"from": "crushn8r.net", "to": "Crush-Ehnaydir dot net"},
    {"from": "crushn8r.com", "to": "Crush-Ehnaydir dot com"},
    {"from": "CREW'd", "to": "crewd"},
    {"from": "CREW’d", "to": "crewd"}
  ]
}
```

## EOF
