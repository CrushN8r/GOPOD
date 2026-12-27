# Comm check

**Status:** WIP
- **summary:** The bottom input bar's check: every numpad key and every drop-down choice reaches the persona its card names. What you type doesn't matter.
- **folder:** drop-in

---

The comm check is strictly the bottom input bar's check, played by hand: you press a numpad key
(or pick a choice in the bar's drop-down) and send anything. What you type doesn't matter; the check
is only where it lands.

1. **The source of truth** is each persona's card: its `- key:` line (KP3, NumLock on or off). The
   numpad and the drop-down both read it, so both must land on that persona.
2. **Each send** is marked against it: the key or choice used, who it reached, and a tick, or a
   cross with who it should have reached.
3. **The list** is every live key, both NumLock layers, plus the drop-down's choices, the `*` key
   (the Brobots) and the `.` key (any persona). An unassigned key is listed as unassigned, not failed.
4. **It ends** when every key and choice has a mark, or with `system-stop-runs` / 000. Its result is one
   line: "comm check: {landed}/{total} keys and choices land right".
5. **Not in it:** questions about who anyone is, the crews, the game welcome.

Not built yet: the steps below only open and close it.

---

## SECTION: OPENER

## STEP reporter_gap_0101

> TEXT:

---

## SECTION: CLOSING

## STEP brobots_exit_0201

> TEXT:
