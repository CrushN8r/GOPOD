# Topic schema

- **summary:** What a topic card holds: its required and optional fields.

---

## Required
1. label: `# <label>` - how the Brobots name the topic
2. chapter: the chapter it belongs to - a chapter's `# <title>` (chapter-schema.md)
3. words: the words in a question that load the topic
4. summary: what a summary ask shows, pieces split by |
5. source: the repo file that tells the topic in full

## Optional
1. ask N: each value point's own question, so the point can be won
2. value points - `say N`, `notes N`, or numbered points after `---`; a card with none is an explainer, nothing to win
3. ask
4. pictures
5. reminder
6. pre
7. post
8. closing
9. sentences
10. start line
11. end line
