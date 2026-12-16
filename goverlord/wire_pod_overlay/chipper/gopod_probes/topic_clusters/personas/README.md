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
- `behaviours/` holds how personas are (addressing, dials, nicknames, spice ...); `brobots.md` there is
  the shared Brobots persona. How answers are built, the game rules and the jobs are the company's:
  `company/ops_manual/`.

## A persona card
- **Head** - `# <full name>`, `- **nickname:**`, `- **job:**`, `- **words:**`, `- **ask:**`. Written
  here and nowhere else: settings, prompts, headers and the brain bubble fill from them
  (`{name}`, `{nickname}`, `{job}`; other cards use `{DOC.name}`, `{BUTLER.nickname}` ...).
- `---`
- **Self** - nickname (banter only), formal name, job title.
- **Voice** - how I talk.
- **Banter** - nicknames and their stories. Company time is formal names.
- **The name** - what it means and how it's said (not said in answers).
- **Lingo** - how my names are said: `word = said` (`CHALK = chock`).

Points are numbered `1.` `2.` ...; a point ending "(to come)" is never said. A group folder's README holds what its personas share (`## Our history`).
The brain bubble's "My relationships:" is the job card's **Who I answer to** and **Who works with me**. Edit a line, then `wpr 2`.

## Four personas, two robots
- `brobot-1.md`, `brobot-2.md` - the Brobots themselves, party-bro GOPOD reps, at the dial's 0%.
- `barfallonyou-spewer.md` (DOC) and `pippen-stall.md` (PIP) - host and sidekick at the dial's 100%,
  answering from the same two robots. A robot's card names the persona it hosts (`hosts:`).
- The Brobots' cards add **Who I am**, **Role**, **My way through an answer** and **Signature**.

## The schemas
The Ops manual holds them (`company/ops_manual/schemas/`): `persona-schema.md` is the master persona card, `company-schema.md` the master company
card - copy one to make a new one. Every restart checks each card against them; anything missing
is listed "to fix" in the journal.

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
