# Persona names

- **words:** persona names, persona name, a persona's name, rename a persona, nickname, nicknames, one home, numpad key pointer
- **summary:** A persona's name lives on its persona card only; everything else points at the persona by its numpad key and short ID, and gets the name fresh from the card.

---

1. A persona's name and nickname live on its persona card (personas/), nowhere else - renaming a persona is one edit, on its card.
2. The session aura gets names from the cards, live.
3. Everywhere else points at the persona, numpad key then short ID: `{KP9 CAMEO}` is her name, `{KP9 CAMEO.nickname}` her nickname (also `.job`, `.call`) - filled fresh from the card when it's read or said. A name stays a name and a nickname a nickname.
4. Keymaps are the system's, not a song's: a song never writes which key a persona is on, or its name - it gets both from the session aura when it runs.
5. Anything written twice that could be looked up fresh is looked up, even inside a scripted run.
6. Human pages (the numpad table, the studio's pages) build their name lists from the cards, so they can't go stale.
7. Copies on purpose: the persona lock (it catches an unintended rename) and the tests. Not a persona's name: "Brobot 1" and "Brobot 2", the call name in every question.
8. The copies left may only come down (TestPersonaNamesOneHome, locks/persona_names_soft_lock.json), and every pointer must name a real persona on its own key (TestPersonaPointersResolve).
