# Cozmos

- **summary:** The interns' Cozmos: each Cozmo's stay-connected helper - its wake call - on the machine joined to its Wi-Fi, and everything a Cozmo can do - the one place it's kept.

---

1. cozmo_keep.py serve - the helper: keeps the Cozmo connected and awake, reconnects when it drops off. GOPOD copies it to each Cozmo's bridge and starts it.
2. cozmo_keep.py status - is the Cozmo connected (the interns' quiet check).
3. cozmo_keep.py play - plays a sound on the Cozmo; GOPOD sends an intern's voice with the Cozmo effect (settings: cozmos), and the mouth's shape for each of its sounds.
4. cozmo_keep.py look - its face's look, eyes and the mouth it speaks with (shown only while a voice plays): neutral, happy, excitement, sleepy and more (cozmo_keep.py looks lists them). GOPOD changes it at the show's moments (settings: cozmos, looks).
5. cozmo_keep.py mouth - the mouth's eight shapes one after another, to look at: rest, MBP, FV, AA, EE, OH, L, TH.
6. cozmo_keep.py release / back - lets go of the Cozmo so a phone's Cozmo app can connect, until back; GOPOD doesn't take it back by itself.
7. cozmo_keep.py nod / arm - the Vectors' head nod and arm lift, on a Cozmo (the aliases cozmo11 to cozmo23).
8. cozmo_keep.py show B 12 - a Bingo ball's letter or number in a ball on its face for 12 s, then the eyes again (show off ends it). Bingo Test shows each called ball: the letter on Cozmo 1, the number on Cozmo 2.
9. Asleep like a Vector (the helper, by itself): while its head is tilted down and nothing else is going on, now and then (every 45 to 120 s) its head comes up to level, stays 3 to 6 s, and goes back down (NAP in cozmo_keep.py). Its eyes are shut while its head is down, open as it comes up and shut again going back down; now and then (every 20 to 60 s) one eye, left or right, opens for 1.5 to 3 s. A command or its voice opens them, for 30 s. Quiet a minute (no command, not speaking), it puts its own head down and goes to sleep.

## What a Cozmo can do

| Feature | PyCozmo | In GOPOD |
|---------|---------|----------|
| arm lift | `move_lift`, `set_lift_height` | arm lift block |
| head nod | `move_head`, `set_head_angle` | nod block |
| swivel | `turn_in_place`, `drive_wheels` | swivel block |
| animations | `play_anim`, `play_anim_group` | plays block |
| face looks | the procedural face | looks block |
| a sound | `play_audio`, `set_volume` | the interns' voices |
| cube lights | cube `CubeLights` | cubes alias, Explore's food |
| explore | drive, cliff stop, the app's feeding clips (anims/anim_energy_*), go home by its own pose; meals (meals.json on its bridge) | Explore and feed songs, explore block, cozmo1 explore / feed / home |
| next: drive forward or back | `drive_straight` | |
| next: drive a curve | `drive_arc` | |
| next: go to a spot | `go_to_pose` | |
| next: stop | `stop_all_motors` | |
| next: backpack lights | `set_backpack_lights`, `set_all_backpack_lights` | |
| next: head light (night vision) | `set_head_light` | |
| next: a picture on its face | `display_image`, `clear_screen` | |
| camera | `enable_camera` in colour, OpenCV finds the charging cube's cyan | feeding's drive to the cube, cozmo1 seecube |
| next: sensing | cliff, cube tapped, cube moved, picked up | |

The Cozmo app's own clips are not in this repo (they are Anki's). They come from PyCozmo's resources
download (`pycozmo_resources.py download`, the app's files) and sit in `~/.gopod_alias_lib/cozmos/anims/`
and on each bridge in `~/.gopod_cozmo/anims/`. The feeding uses `anim_energy_*.bin` and
`anim_gamesetup_01.bin`.

A Cozmo speaks in the voice of whoever wears it (their persona card's robot line): GOPOD makes each line in
their voice once and keeps it, then puts the Cozmo effect on it (settings: cozmos pitch_cents, fx_chain) - the
same way for a chat answer and for the feeding's words (`/api-sdk/gopod_robot_line`, robot + text: the wav,
its mouth shapes in X-Gopod-Mouth). The feeding copies its words to the bridge (`voice/feed_<word>.wav`).
Whenever it speaks, its head comes up to at least level, so its mouth is seen.
