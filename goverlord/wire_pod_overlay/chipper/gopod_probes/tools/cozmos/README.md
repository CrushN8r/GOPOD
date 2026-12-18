# Cozmos

- **summary:** The interns' Cozmos: each Cozmo's stay-connected helper - its wake call - on the machine joined to its Wi-Fi.

---

1. cozmo_keep.py serve - the helper: keeps the Cozmo connected and awake, reconnects when it drops off. GOPOD copies it to each Cozmo's bridge and starts it.
2. cozmo_keep.py status - is the Cozmo connected (the interns' quiet check).
3. cozmo_keep.py play - plays a sound on the Cozmo; GOPOD sends an intern's voice with the Cozmo effect (settings: cozmos).
4. cozmo_keep.py look - its face's look, eyes and the mouth it speaks with (shown only while a voice plays): neutral, happy, excitement, sleepy and more (cozmo_keep.py looks lists them). GOPOD changes it at the show's moments (settings: cozmos, looks).
5. cozmo_keep.py nod / arm - the Vectors' head nod and arm lift, on a Cozmo (the aliases cozmo11 to cozmo23).
