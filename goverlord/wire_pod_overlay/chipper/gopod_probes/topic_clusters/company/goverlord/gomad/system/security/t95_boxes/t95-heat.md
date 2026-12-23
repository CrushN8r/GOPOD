# The T95 boxes' heat

- **words:** t95 heat, t95 temperature, hot t95, overheating, box too hot
- **summary:** The T95 boxes run hot: older T95 minis shut down hard at 100°C, and they run reliably under 85 to 90°C under load. Each box's guard reads its temperature with every Cozmo check and warns once when it reaches 85°C.

---

## The boxes
1. T95 box 1: Cozmo 1's bridge (Git Repo's Cozmo) - on the home network's cable, with a USB fan - guard INTEL 404 PNFH (BUZZER)
2. T95 box 2: Cozmo 2's bridge (Cache PYC's Cozmo) - on the Jetson's cable - guard INTEL 404 PNFT (SWITCH)

## The overheating concern
1. 100°C is the hard shutdown on these older T95 minis: the box turns itself off, and its Cozmo drops with it.
2. Aim to stay under 85 to 90°C under load for reliable operation.
3. Give each box air: not boxed in, not stacked, not in the sun; a small fan helps if it runs hot.

## Its guard's heat warning, with every Cozmo check (battery_watch)
1. t95_hot_c: 85
2. t95_cool_c: 80
3. t95_hot: Security warning: {box} is running hot, {c} degrees. It shuts down at 100. Give it some air.
4. t95_cool: Security: {box} is back down to {c} degrees.
