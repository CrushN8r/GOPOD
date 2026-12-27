# Topic schema

- **summary:** What a topic card holds: its required and optional fields.

---

## Required
1. label: `# <label>` - how the Brobots name the topic
2. chapter: the chapter it belongs to - a chapter's `# <title>` (chapter-schema.md)
3. words: the words in a question that load the topic
4. summary: what a summary ask shows, pieces split by |
5. source: the repo file that tells the topic in full

## Value points - every topic card has them
1. Numbered points after `---`: one value point each - the leaf, the last level a topic is dug to; nothing under a leaf is a value point.
2. No numbered points: the whole card is one value point.
3. Taking part in the chat is taking part in the game: an answer from any card wins its value point.

## Optional
1. ask N: each value point's own question, so the point can be won
2. say N, notes N: how a value point is said (say N only when the spoken words differ from point N - each fact is written once); notes N are the leaf's contents, details the reply may add or leave out, the point itself always given (value_points.leaf); misc detail is a plain line after the list - can still be part of an answer if it comes up, but not a game playable value point (0 value)
3. ask
4. pictures
5. reminder
6. pre
7. post
8. closing
9. sentences
10. start line
11. end line
