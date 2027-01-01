# Topic cluster template

- **summary:** A topic cluster is one chapter of the GOPOD game: a folder with a `chapter.md` and one topic file per topic - readable markdown files, the same format everywhere.

---

The rules for every template live in the company's Ops manual (company/ops_manual/math-aftermath-news-channel.md, "## Our templates"), its schemas in company/ops_manual/schemas/; this folder is the copy-from example.

A topic cluster is one chapter of the GOPOD game: a folder with a `chapter.md` and one topic
file per topic - readable markdown files, the same format everywhere. The game's topics drive the repo: each topic tells one thing GOPOD presents,
names the repo file that tells it in full, and shows up on [BROBOT_ASKS.md](../../../../../../docs/BROBOT_ASKS.md).

**To start a new cluster:** copy this folder into `gopod_probes/topic_clusters/company/ops_manual/4_go_for_it/` as
`NN_your_cluster/` (`NN` sets its place among the chapters), rename `01_example_topic.md`
(`NN_topic_name.md` - the name after the number is the topic's name), and fill in each line.
A new cluster is a drop-in (its chapter.md says `- **folder:** drop-in`); it plays by the drop-in rules
in the Ops manual, game_rules/drop-in-folders.md: each card's words lead with the cluster's own name
("laptop doctor drop off"), so a question that names it lands on the card that answers it.
This folder itself is never loaded (a folder named `_...` is a template).

**Any folder can be added, edited or removed while GOPOD runs.** Once it has stopped changing it's in
(or out of) the game within seconds, between replies, never during a run; no restart. Only a
card with something on it plays. A missing `chapter.md` or `words` line is filled from the folder's or
card's own name. If the cards don't read, GOPOD plays on with the last good ones and the guard says
what's wrong.

**A client's folder** is named `NN_client_<name>`: it plays on this machine, and git never takes it, so
names and family details stay private. Its pictures go in `webroot/pictures/client_<name>/`, private too.

## The schemas

All the schemas live in the Ops manual, `company/ops_manual/schemas/`: `topic-schema.md` (a game
card), `chapter-schema.md` (a chapter), `run-schema.md` (a run card) and `answer-chain-schema.md`
(an answer chain) list the required and optional lines; the
system check (`gopodSchemaCheck`, every restart) measures every game card in the root docs and every chapter against
them, and lists a gap "to fix". Songs have `song-schema.md` and `llm-warm-schema.md`, personas
`persona-schema.md`, the company `company-schema.md` - all in the same folder.

## `chapter.md`

| Line | What it is |
|---|---|
| `# <title>` | The chapter's name - it's also the chapter egg's title. |
| `- **summary:**` | One line on what the chapter covers. |

## A topic file

Its label as the heading, each setting a list line (`- **words:** rig, gear`), a `---` line
(a blank line on both sides), then the facts the Brobots get. `system-topic` keeps the same format.

| Line | What it is |
|---|---|
| `# <label>` | How the Brobots name the topic in a reminder ("the rig"). No heading = never named in a reminder. |
| `- **words:**` | The words in a question that load the topic, comma separated. |
| `- **ask:**` | Its ask on BROBOT_ASKS.md. Left out = "Tell me about <label>". |
| `- **summary:**` | What a summary ask ("Tell me about the rig", "the rig?") shows in the notice bubble and the Brobot riffs on. Pieces split by `\|`. |
| `- **source:**` | The repo file that tells this topic in full. `system-check` flags the topic when that file changes after it. |
| `- **pictures:**` | Pictures shown with the topic, from `webroot/pictures/` (with their folder). |
| `- **reminder:**` | The line a Brobot uses to remind the room of this topic. |
| `- **pre:**` | The Brobot's note before the room has covered this topic - sell it with attitude, never make a fact up. Left out = `topic_asks.pre_default`. |
| `- **post:**` | His note once it's covered (a value point given) - build on it, don't repeat. Left out = `topic_asks.post_default`. |
| `- **closing:**` | A closing remark at the end of his answer once it's covered - like Bingo's "I Won!" Left out = none. |
| `- **say N:**` | Only when the spoken words differ from value point N (a shorter line to say). Left out = point N is said word for word, as written. |
| `- **notes N:**` | Value point N in note form: `title \| note \| note`. The model flavours the notes; a point with notes has no exact line. |

After `---`: an opening line, then the value points, numbered `1.` `2.` `3.`, revealed one at a
time.

A song's before and after is different: whether it has played - its `experiences` entry in the
settings (Bingo, the nap, the fart joke).

Optional lines: `- **sentences:**` (its own sentence budget), `- **start line:**` / `- **end line:**` (a scripted
line at the start or end of the answer).

A folder's head card (README.md) can say what the folder holds: `- **holds:** game` (the game's
chapters), `company` (the company's own cards), `system` (the system's cards), `aliases` (the alias
cards). The code finds those folders by this line, never by their path - move or rename a folder and
keep its `holds` line, and nothing else changes.

Personas and jobs are separate: a persona's own card lives in `personas/` (who it is); a job folder in
`company/` says who holds the job in its head card: `- **assigned to:** Brobot 1, DOC`. Reassign a job
by editing that line - no card moves.

## After adding a cluster

1. Add a game question per value point on the card itself - an `ask N:` head line
   ("- **ask 1:** Brobot 2, ...") - the cross-check that each point can be won.
2. Run the build (the game sweep and `TestBrobotAsksPageMatches` check it), then write the asks
   page again: `GOPOD_WRITE_ASKS=1 deploy_overlay_build.sh`.
3. `system-check` in the chat.

## The master format

The topic-cluster md is GOPOD's one format for anything the game reads:
a `# <label>` heading, its settings as `- **key:** value` lines, a `---` line, then its content. One
reader (`gopodTopicHeadKV`) for every kind.

| Kind | Where | Its head | Its content |
|---|---|---|---|
| A topic | `gopod_probes/topic_clusters/company/ops_manual/4_go_for_it/NN_*/NN_*.md` | the lines above | the value points, `1.` `2.` ... |
| A persona profile | `gopod_probes/topic_clusters/personas/<group>/<name>.md` | `# <full name>`, `nickname`, `job`, `words`, `ask` | `## Self`, `## Voice`, `## Partner and banter`, `## The name`, each its points `1.` `2.` ... |

A persona's labels - its full name (the `# ` label), nickname and job name - are written only in its
profile's head; everything else fills from them (`{name}`, `{nickname}`, `{job}`).
