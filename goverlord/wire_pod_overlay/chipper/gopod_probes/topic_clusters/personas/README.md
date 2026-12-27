# Personas

- **summary:** One card per chat participant - who each one is; the company assigns their jobs.

---

One card per chat participant. The file name is the persona's full name in small letters with
dashes (`chalk-bored.md`, `keynote-vale.md`); a card is found by its file name wherever it sits.

## The folders are the chain of command
- `company/ops_manual/math-aftermath-news-channel.md` holds the chain line.
- Under `company/`, the folder a card sits in is its crew: the top folder the crew, the folders
  under it its part. KEYS' crew bubble reads them live (`{crews}`); move or rename a folder and it
  follows.
- Each persona's job card in the company (`company/ops_manual/jobs/job_descriptions/`, named after
  the card: `git-repo-job.md`) holds the work side: duties, work partners, who I answer to, who works
  with me, who answers to me. Each card names its group's shared root
  (`- **root:**`, the `group-*.md` in `company/4_groups/`). The root's lines come first, then the
  persona's own.
- `behaviours/` holds how personas are (addressing, DocBS, PipTA, nicknames, spice ...); `brobots.md` there is
  the shared Brobots persona. How answers are built, the game rules and the jobs are the company's:
  `company/ops_manual/`.

## A persona card
The card comes first: the chat, the blocks page and the shop all read from it. Every card holds:
1. **Who** - `# <full name>`, `- nickname:`, `- job:` and the **Self** section. Written here and nowhere
   else: settings, prompts, headers and the brain bubble fill from them (`{name}`, `{nickname}`, `{job}`;
   other cards use `{DOC.name}`, `{BUTLER.nickname}` ...).
2. **What they can do** - `- robot:` (the robot they have today, like a suit - `Cozmo 1`; change the line and it's theirs; or `none, voice only`), `- key:` (their numpad
   key today: `KP3`, or `KP3 off` with NumLock off) and `- can do:`, what
   that body has. A command goes to every robot: each one that can does it, no match - next robot
   (`robot_commands_001.py`). **Voice** is how they talk; the voice itself is in the settings (`reporter_voices.hosts`).
3. **The words people use** - `- people call me:`, and `- words:` when there are more.
4. **The facts, most important first** - one fact a line, numbered `1.` `2.` ..., in this order: **Self**,
   **Voice**, **Banter** (nicknames and their stories; company time is formal names), **The name** (what it
   means and how it's said; not said in answers), **Lingo** (`CHALK = chock`). `- summary:` is the card in one line.
5. **Anything missing** says "(to come)" - it is never said out loud, and nobody makes it up.

The master card is `persona-schema.md`. Every restart and every deploy checks each card against it and names
what's missing, blank, out of order or misnumbered.

A group folder's README holds what its personas share (`## Our history`).
The brain bubble's "My relationships:" is the job card's **Who I answer to** and **Who works with me**. Edit a line, then `wpr 2`.

## Four personas, two robots
- `brobot-1.md`, `brobot-2.md` - the Brobots themselves, party-bro GOPOD reps.
- `doctrine-barfallonyou-spewer.md` (DOC) and `pippen-stall.md` (PIP) - host and sidekick,
  answering from the same two robots. A robot's card names the persona it hosts (`hosts:`).
- The Brobots' cards add **Who I am**, **Role**, **My way through an answer** and **Signature**.

## The schemas
The Ops manual holds them (`company/ops_manual/schemas/`): `persona-schema.md` is the master persona card, `company-schema.md` the master company
card - copy one to make a new one. Anything missing is listed "to fix" in the journal.

## Cards
1. [Behaviours](behaviours/README.md)
2. [Brobots](brobots/README.md)
3. [Butlers](butlers/README.md)
4. [Content creators](content_creators/README.md)
5. [Goverlord](goverlord/README.md)
6. [Hosts](hosts/README.md)
7. [Humans](humans/README.md)
8. [Interns](interns/README.md)
9. [Reporters](reporters/README.md)
10. [Security guards](security_guards/README.md)
11. [Wordplayers](wordplayers/README.md)
