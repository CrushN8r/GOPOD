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
| explore | drive, cliff stop, cube shake; meals (meals.json on its bridge) | Explore song, explore block, cozmo1 explore |
| next: drive forward or back | `drive_straight` | |
| next: drive a curve | `drive_arc` | |
| next: go to a spot | `go_to_pose` | |
| next: stop | `stop_all_motors` | |
| next: backpack lights | `set_backpack_lights`, `set_all_backpack_lights` | |
| next: head light (night vision) | `set_head_light` | |
| next: a picture on its face | `display_image`, `clear_screen` | |
| next: camera feed | `enable_camera` | |
| next: sensing | cliff, cube tapped, cube moved, picked up | |
