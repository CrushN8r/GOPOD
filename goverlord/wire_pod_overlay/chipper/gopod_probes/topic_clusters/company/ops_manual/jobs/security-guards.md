# Security guards - their job

- **words:** security, guard, guards, security sweep, not detected, buzzer, switch
- **summary:** The security guards' job: each watches his Brobot's battery and warns him, sweeps him before every run, switches him to his page voice when his robot isn't detected and back when it is - every robot body, the Brobots, the Cozmos and each other's Scouts - and checks the folders for new, changed and removed cards every few seconds.

---

## His guard's warning and his answer (battery_watch)
1. guard_warning: Security warning: {brobot} is low, {volts} volts.
2. guard_handover: {brobot}, what say you on this, {title} {nickname}?
3. reply: Yeah... {line}

## Before every run: the guards' security sweep (battery_watch)
1. sweep_clear: {brobot} is charged and ready. | {brobot}, {volts} volts. Good to go! | {brobot} checks out at {volts} volts. Clear to proceed.
2. sweep_missing: {brobot} isn't showing up. Holding the run. | No sign of {brobot}. Not good to go. | {brobot} isn't here yet. Holding the run.
3. sweep_low: {brobot} is low, {volts} volts. Not good to go yet. | {brobot} needs a charge, only {volts} volts. Holding here. | {brobot}, {volts} volts. Not enough power to go on.
4. sweep_full: {brobot} is full on {his} charger and ready. | {brobot}, {volts} volts, full on {his} charger. Good to go! | {brobot} is topped up on {his} charger. Clear to proceed.
5. sweep_wait_seconds: 20
6. sweep_stop: Thank you, security. {who} can't go on yet, so I'm stopping the run. Charge up, then start it again.

## Not detected: any robot body's guard switches its persona to the page voice, and back (battery_watch)
1. guard_down: Security alert: {brobot} not detected. Switching {him} to {his} page voice.
2. guard_back: Security: {brobot} detected. {His} own voice is back.

## The guards' folder check, every few seconds: a folder added, changed or removed is in the game at once (battery_watch)
1. folder_new: Security: {cards} new card(s) found in {folder}. They're in the game now.
2. folder_gap: Security: {card} has a format gap - {gap}. It plays, but please fix it.
3. folder_kept: Security: the new cards don't read - {gap}. We're playing the last good ones.
4. folder_seconds: 3

## Off the network: the key to reach his robot (battery_watch)
1. ssh_key: ~/.ssh/vector_unlock/ssh_root_key

## With each battery reading: his robot's temperature, logged (battery_watch)
1. temp_every_seconds: 60
2. temp_change_c: 1
