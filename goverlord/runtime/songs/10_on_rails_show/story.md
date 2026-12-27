# On-Rails Show

**Status:** WIP
- **summary:** The whole GOPOD demo as one track the robots carry to the end: wake, personalities, coordinated action, content capture, clean close, with or without anyone pressing a key.
- **folder:** drop-in

---

The robots are the rails; the human is the passive player. Not built yet: the steps below only
open and close it.

1. **One track:** the show is the songs below, in order. Each one plays start to finish, then the
   next one starts.

   | Beat | Song |
   |---|---|
   | Wake | Brobots Ready (06) |
   | Personalities | Rapid Fire (04) |
   | Coordinated action | Wave Call (07), Rapid Fire Beats (05) |
   | Content capture | Cams Check (02) |
   | Clean close | Brobots Nap (101) |

   A first draft of the order: swap a song in or out by its folder.
2. **Forward motion:** after a set quiet time with no voice or key, the next beat plays on its own.
   A voice or key in the meantime is answered, then the track goes on from where it was.
3. **The next signal is always showing:** whichever robot is up next gives a sign that it's coming
   (a line, a look, a move).
4. **Fail forward:** a robot that drops out sits its beats out and the others cover them; the
   track never waits for it.
5. **Zero-button finish:** started once, it runs to the close whether anyone joins in or walks away.
   `system-stop-runs` or 000 ends it early.

---

## SECTION: OPENER

## STEP reporter_gap_0101

> TEXT:

---

## SECTION: CLOSING

## STEP brobots_exit_0201

> TEXT:
