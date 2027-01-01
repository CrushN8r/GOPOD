# Card schema

- **summary:** What every card in the repo holds - the one template all cards and folders share; each kind of card adds its own lines on top (its own schema).

---

## Required
1. label: `# <title>` - the card's name
2. summary: one line on what the card covers - the wide sweep's answer

## Required on playable cards (company/, docs/alias_play_studio/, docs/gopod_projects/ - a chapter.md is a chapter)
1. words: the words in a question that pick the card (a persona's "people call me" counts)

## Optional
1. words: on every other card - the code and picture folders
2. ask: the questions the card answers
3. about: one line on what the card is for

## Folders
1. Every folder is a topic cluster: its README.md is its card, the same template.
2. A folder's README.md links the README.md of each folder inside it - one level down is enough; from the repo's README.md every folder is reached, link by link.
3. The wide sweep reads the outer cards first; deeper folders are reached as the question goes deeper.

## Kinds - each adds its own lines (its own schema)
1. Game topic card: [Topic schema](topic-schema.md)
2. Chapter: [Chapter schema](chapter-schema.md)
3. Persona card: [Persona schema](persona-schema.md) - a persona card's Self holds what a summary would
4. Job card: [Job schema](job-schema.md)
5. Company card: [Company schema](company-schema.md)
6. Song folder: [Song schema](song-schema.md) - its story.md is the song's score
7. Always-in-play card (_always/): no summary - its answer is built live (What else: the topics left to cover)
