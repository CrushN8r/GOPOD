# GOPOD system texts
- **words:** system text, system messages, system window, terminal bubble
- **ask:** What does the system say back to a system- command?
- **see also:** system-help (the commands these answer), dizzy-brobots, weather_run
- **summary:** What the system says back to each system- command, one line each.
---

## System reload (system_text)
1. system_reload.read_again: cards read again: {chapters} chapters - the game, value points and reminders as they are now

## Robot call (system_text)
1. robot_call.didn_t_wake_no_behavior: didn't wake (no behavior control in 8 s - asleep on the charger, or off?)
2. robot_call.not_connected_to_wire_pod: not connected to Wire-Pod

## System edit (system_text)
1. system_edit.brobots_lingo: brobots lingo: {word} = {said}{after_restart}
2. system_edit.brobots_lingo_no_in_it: brobots lingo: no {word} in it.
3. system_edit.brobots_lingo_taken_out: brobots lingo: {word} taken out{after_restart}
4. system_edit.is_a_list_or_a: {dotted} is a list or a group - system-add / system-remove change its items, or system-set {dotted}.<key> one value.
5. system_edit.lingo: {lingo} lingo: {word} = {said}{after_restart}
6. system_edit.lingo_taken_out: {lingo} lingo: {word} taken out{after_restart}
7. system_edit.native_voice_answers_wire_pod: Native voice answers (Wire-Pod's own: "Hey Vector, what time is it" and the rest): {state} - system-native on|off
8. system_edit.no_setting: no setting {dotted}.
9. system_edit.no_setting_system_locate_word: no setting {dotted} (system-locate <word> finds one).
10. system_edit.no_topic_system_topic_lists: no topic {arg1} - system-topic lists them.
11. system_edit.not_changed: {dotted}: not changed - {error}
12. system_edit.not_changed_2: {arg0} {dotted}: not changed - {error}
13. system_edit.not_restarted_wire_pod_wouldn: Not restarted - Wire-Pod wouldn't start with the settings as they are: {error}
14. system_edit.numpad_off: Numpad off: {value}
15. system_edit.numpad_on: Numpad on: {value}
16. system_edit.path_item_e_g_managers: {arg0} <path> <item> - e.g. {arg0} managers.who_words what's your name
17. system_edit.restarting_wire_pod_forced_like: Restarting Wire-Pod (forced, like wpr 2; {audio}) - the page reloads itself when it's back; click Log once for sound.
18. system_edit.system_lingo_brobots_not_changed: system-lingo brobots: not changed - the list wouldn't read
19. system_edit.system_lingo_brobots_reporters_butler: system-lingo <brobots|reporters|butler> <word> = <said> / remove <word> / (just the lingo: its list)
20. system_edit.system_lingo_brobots_reporters_or: system-lingo: brobots, reporters or butler.
21. system_edit.system_lingo_brobots_the_pronunciation: system-lingo brobots: the pronunciation list isn't found in {file}
22. system_edit.system_lingo_not_changed: system-lingo {lingo}: not changed - {error}
23. system_edit.system_numpad_on_off_the: system-numpad on|off - the numpad keys as push-to-talk; alone: each key.
24. system_edit.system_score_song: system-score <song> - {names}
25. system_edit.system_topic_topic_words_add: system-topic <topic> [words add|remove <word> | words <a, b, c> | point <text> | point <n> <text> | point <n> remove | label|reminder|pictures <text>]\ntopics: {names}
26. system_edit.in_a_cluster: {dotted} is in the topic-cluster {file} now - edit it there, then system-restart.
topics: {names}
26. system_edit.system_topic_words_point_label: system-topic {arg1} words | point | label | reminder | pictures ...
27. system_edit.words: {arg1} words: {words}
28. system_edit.topic_point: point {n}: {point}
29. system_edit.topic_point_taken_out: point {n} taken out
30. system_edit.topic_words: words: {words}

## System extras (system_text)
1. system_extras.edge_tpu_worker: Edge TPU worker: {value}
2. system_extras.edge_tpu_worker_not_ready: Edge TPU worker: not ready after 30 s.
3. system_extras.edge_tpu_worker_ready: Edge TPU worker: ready.
4. system_extras.system_chat_save_no_saved: system-chat-save: no saved sessions.
5. system_extras.system_chat_save_no_session: system-chat-save: no session {arg1} (its folder name, e.g. 154136_session)
6. system_extras.system_chats_words_operator_brobots: system-chats <words> [operator|brobots|managers]
7. system_extras.system_menu_theme: system-menu-theme <{names}>
8. system_extras.system_menu_theme_f5_to: system-menu-theme: {arg1} - F5 to see it (system-undo puts it back one value at a time)
9. system_extras.system_menu_theme_then_f5: system-menu-theme <{names}> (then F5)
10. system_extras.system_numpad_the_key_map: system-numpad: the key map can't be read - {error}
11. system_extras.chat_saved: system-chat-save: {n} lines -> {file}
12. system_extras.chats_found: system-chats "{words}": {found} found in {sessions} sessions
13. system_extras.numpad_layout_now: Numpad layout: {layout} (layouts: {names}) - system-numpad-layout <name> to switch.
14. system_extras.numpad_layout_names: system-numpad-layout <{names}>
15. system_extras.numpad_layout_set: Numpad layout: {layout} - F5 the chat page to use it.
16. system_extras.usb_panel: {who}'s panel - {boss} assigned it
17. system_extras.usb_ports: USB ports ({n}), live:
18. system_extras.usb_out: not plugged in
19. system_extras.usb_rest: also plugged in:
20. system_extras.weather_map: Weather RUN > {api} ({place}):
21. system_extras.weather_map_row: step {steps} {piece} > {call}: {fields}
22. system_extras.weather_map_offline: no reading: {error}

## System locate (system_text)
1. system_locate.can_t_read_it: {value} (can't read it)
2. system_locate.no_step_in_system_set: no step {id} in {dir} - system-set {dir} lists them.
3. system_locate.not_in_it: {value} (not in it)
4. system_locate.nothing_named_in_the_settings: nothing named "{word}" in the settings or songs - system-locate shows how to use it.

## System more (system_text)
1. system_more.system_undo_not_undone_has: system-undo: not undone - {path} has changed since "{what}" ({at}). Edit it by hand: system-locate.
2. system_more.system_undo_nothing_to_undo: system-undo: nothing to undo.
3. system_more.system_undo_undid: system-undo: undid "{what}" ({at}){left}

## System play (system_text)
1. system_play.apply_phcal_tweaks_before_a: Apply phcal tweaks before a live system-play: {value} - system-tweaks on|off
2. system_play.calibrating_its_values_tmp_gopod: Calibrating: {args} ({value}). Its values: /tmp/gopod_system_play.log
3. system_play.isn_t_a_golden_engine: {dir} isn't a golden-engine song.
4. system_play.reporter_gap_for_system_play: Reporter gap for system-play: {now} - system-gap <seconds> | off | default
5. system_play.system_calibrate_usage: system-calibrate <arm|nod|danger|cube> <1|2> [reps] [--hold S] [--speed N] [--cycles N] [--volume N] [dry]
6. system_play.system_calibrate_words_numbers_and: system-calibrate: "{w}"? - words, numbers and --options only.
7. system_play.system_gap_seconds_off_default: system-gap <seconds> | off | default
8. system_play.system_play_needs_a_step: system-play: {w} needs a step.
9. system_play.system_play_robot_1_or: system-play: robot 1 or robot 2.
10. system_play.system_play_song_from_step: system-play <song> [from <step>] [to <step>] [robot 1|2] [dry] - steps by id or number (system-score <song>).
11. system_play.system_play_system_play_song: system-play: "{value}"? - system-play <song> [from <step>] [to <step>] [robot 1|2] [dry]
12. system_play.no_step: no step {step} in {song} (system-score {song} lists them)
13. system_play.playing: Playing {song}, {what}, robot {robot}, {mode}. system-stop-runs stops it. (log: /tmp/gopod_system_play.log)

## System robots (system_text)
1. system_robots.animation_tokens: animation tokens: {value}
2. system_robots.doing: doing {arg}
3. system_robots.is_learning_s_face_look: {brobot} is learning {arg1}'s face - look at him.
4. system_robots.knows: {brobot} knows: {names}
5. system_robots.knows_no_faces_yet_system: {brobot} knows no faces yet - system-faces add <name> {value}
6. system_robots.no_face: no face {arg1}
7. system_robots.no_stats_yet_the_robot: no stats yet (the robot keeps none)
8. system_robots.played: played {arg}
9. system_robots.played_2: played {name}
10. system_robots.said: said ({value})
11. system_robots.sleep_started: every robot to sleep - GOPOD's sleepy sleep (robots-all-sleep): they wake in 3.5 hours, or on system-wake-all
12. system_robots.set_to: {what} set to {arg}
13. system_robots.system_anim_text_with_1: system-anim <text with {{playAnimationWI||token}}> [1|2|both] - system-anim list for the tokens
14. system_robots.system_brobot_anim_name_1: system-brobot anim <name> [1|2|both] - system-robot anims <word> finds names (anims sleep).
15. system_robots.system_brobot_beat_alias_1: system-brobot beat <alias> [1|2|both]\n{out2}
{out2}
16. system_robots.system_brobot_beat_alias_1_2: system-brobot beat <alias> [1|2|both] - system-brobot beats lists them.
17. system_robots.system_brobot_cube_1_2: system-brobot cube <{names}> [1|2|both]
18. system_robots.system_brobot_eyes_1_2: system-brobot eyes <{eye_colors}> [1|2|both]
19. system_robots.system_brobot_head_lift_speed: system-brobot head|lift <speed, e.g. 3 or -3> | wheels <left> <right> [1|2|both]
20. system_robots.system_brobot_numbers_only: system-brobot {what}: numbers only.
21. system_robots.system_brobot_say_text_1: system-brobot say <text> [1|2|both]
22. system_robots.system_brobot_stats_anims_word: system-brobot stats | anims <word> | anim <name> | cube <name> | volume <0-5> | eyes <{eye_colors}> | locale <en-US> | units c|f | location <place> | timezone <zone> | say <text> | wake | sleep | head|lift <speed> | wheels <left> <right> | camera   [1|2|both]
23. system_robots.system_brobot_units_c_f: system-brobot units c|f [1|2|both]
24. system_robots.system_brobot_volume_0_5: system-brobot volume <0-5> [1|2|both]
25. system_robots.system_faces_add_name_1: system-faces add <name> [1|2] - then look at {brobot}
26. system_robots.system_faces_delete_name_1: system-faces delete <name> [1|2]
27. system_robots.system_faces_done: system-faces {what}: done
28. system_robots.system_faces_list_rename_old: system-faces [list | rename <old> <new> | delete <name> | add <name>] [1|2]
29. system_robots.system_faces_rename_old_new: system-faces rename <old> <new> [1|2]
30. system_robots.system_robot_system_brobot_alone: system-robot: "{what}"? - system-brobot alone lists them.

## System search (system_text)
1. system_search.system_search_no_answer_from: system-search "{q}": no answer from the search ({error}) - is gopod-searxng running?
2. system_search.system_search_nothing_found: system-search "{q}": nothing found.
3. system_search.system_search_words_gopod_s: system-search <words> - GOPOD's own web search (no LLM). To the Brobots: "search <words>".

## System set (system_text)
1. system_set.a_combo_step_its_parts: {where}: a combo step - its parts are edited in knobs.json for now.
2. system_set.give_it_a_value_system: Give it a value: system-set {arg0} {arg1} {arg2} <value>
3. system_set.isn_t_a_field_system: {field} isn't a field system-set writes - system-set lists them.
4. system_set.no_step_in_system_set: no step {id} in {dir} - system-set {dir} lists them.
5. system_set.not_changed: {name}: not changed - {error}
6. system_set.not_changed_2: {where}: not changed - {error}
7. system_set.not_changed_doesn_t_read: {where}: not changed - {name} doesn't read
8. system_set.not_changed_in: {where}: not changed in {name} - {error}
9. system_set.system_set_song_tempo_seconds: system-set <song> tempo <seconds, 0 or more>
10. system_set.takes_effect_after: {name}: {old} -> {raw} ({about}; takes effect after {when})
11. system_set.takes_effect_after_wpr_2: takes effect after wpr 2
12. system_set.takes_effect_at_the_next: takes effect at the next run
13. system_set.tempo_the_next_run_of: {dir} tempo: {out} (the next run of it)
14. system_set.keyboard_only: system commands work from the chat page's keyboard only.

## System tests (system_text)
1. system_tests.no_speaker_named_system_tests: no speaker named (system_tests.audio.sink)
2. system_tests.speaker_and_mic_set: speaker and mic set
3. system_tests.speaker_set_no_mic_with: speaker set, no mic with {source_has} found
4. system_tests.system_audit_is_already_running: system-audit is already running - its result comes here when it's done.
5. system_tests.system_audit_started_everything_but: system-audit started - everything but the robots (a few minutes; keep this page open). Its result comes here.
6. system_tests.audit_last: system-audit: {last}
7. system_tests.didnt_run: didn't run: {why}
8. system_tests.head: system-test: {pass} of {tests} pass
9. system_tests.missing: missing: {missing}
10. system_tests.no_report: no report: {out}
11. system_tests.voices_timed: worker ready {ready}, {timed} of {used} voices in use timed by Vosk
12. system_tests.running: Running {tests} - the result comes here when it's done.
13. system_tests.already_running: A test is already running - its result comes here when it's done.

## System tour (system_text)
1. system_tour.system_tour_a_run_is: system-tour: a run is going - try again after it
2. system_tour.system_tour_no_system_voice: system-tour: no system voice (sign_off.system_role)
3. system_tour.system_tour_stopping_at_the: system-tour: stopping at the next commandment.

## System voices (system_text)
1. system_voices.system_voices_rebuild_no_backup: system-voices-rebuild: no backup folder - {error}
2. system_voices.system_voices_rebuild_the_voice: system-voices-rebuild: the voice folder can't be read - {error}
3. system_voices.rebuild_paused: Paused - system-check found {problems} to look at ({checked} checked):
4. system_voices.rebuild_ready: Backed up {moved} voices. Ready for a restart: wpr 2, then F5 and click Log - every voice is made again at the start.

## System window more (system_text)
1. system_window_more.record_session: Record Session {arg1}.
2. system_window_more.system_record_on_off_record: system-record on|off - Record Session (the page's Record? box)

## Thinking line (system_text)
1. thinking_line.thinking_please_wait: Thinking, please wait.

## Lingo improver (system_text)
1. lingo_improver.title: Lingo improver
2. lingo_improver.intro: Pick a voice, type a line, hear it. Try another spelling until it sounds right, then keep it - it goes into that voice's lingo.
3. lingo_improver.voice: Voice
4. lingo_improver.text: Text
5. lingo_improver.placeholder: Type a word or a line
6. lingo_improver.say: Say it
7. lingo_improver.as_said: As said
8. lingo_improver.word: Word
9. lingo_improver.spelled: Say it as
10. lingo_improver.keep: Keep in the {lingo} lingo
11. lingo_improver.pick_and_type: Pick a voice and type something first.
12. lingo_improver.no_voice_file: The voice file wasn't made - try again.
13. lingo_improver.open: The lingo improver: [open it](/gopod_lingo_improver.html) - pick a voice, type a line, hear it, keep the spelling that sounds right.
14. office_building.open: The GOPOD office buildings: [open them](/gopod_office_building.html) - each part of GOPOD as an office tower, the tip up top, one level deeper per floor down.

## Scout cams (system_text)
1. scout_cams.title: Scout cams
2. scout_cams.cameras: The cameras: the Scouts and the RunCam
3. scout_cams.camera: {name} camera
4. scout_cams.runcam: RunCam
5. scout_cams.fps: fps
6. scout_cams.chip: Vision Chip
7. scout_cams.chip_picture: Vision Chip picture with the objects' boxes
8. scout_cams.source: Source
9. scout_cams.keys: KP+ / KP-
10. scout_cams.keys_do: next / previous camera
11. scout_cams.objects: Objects
12. scout_cams.updated: Updated
13. scout_cams.nothing: nothing it knows
14. scout_cams.starting: starting...
15. scout_cams.no_answer: Wire-Pod didn't answer.
16. scout_cams.no_camera: no camera named {camera}
17. scout_cams.not_plugged_in: the RunCam isn't plugged in
18. scout_cams.no_address: {camera} has no address in local_config
19. scout_cams.did_not_start: {camera}'s camera didn't start: {error}
20. scout_cams.live: live
21. scout_cams.stopped_sending: {camera}'s camera stopped sending
22. scout_cams.nobody_watching: stopped - nobody watching
23. scout_cams.not_saved: picture not saved: {error}
24. scout_cams.tpu_ok: Edge TPU: ok
25. scout_cams.tpu_error: Edge TPU: {error}

## Scrolls (system_text)
1. scriptures.the_gopod_scriptures_are_written: The GOPOD System Scrolls are written again: GOPOD_SYSTEM_SCROLLS.md and its scriptures (docs/system_scrolls/) match the system as it is now.

## Value points golden (system_text)
1. value_points_golden.no_topic_system_topic_lists: no topic {arg1} (system-topic lists them)
2. value_points_golden.how: system-value-points <topic> lists a topic's
3. value_points_golden.no_lock: no lock needed - the value points are read live from the cards each session, and git keeps their history
4. value_points_golden.head: value points: {points} in {topics} topics, read live from the cards

## Voice profiles (system_text)
1. voice_profiles.system_voices_report_3d_week: system-voices-report [3d | week | month | year]

## Typed system (system_text)
1. typed_system.not_a_command: 0 is the system: system-<command>, system-stop-runs, system-start <run>, replay <session>, stop session (system-help lists them). Pick 1-9 to talk.
2. typed_system.dial_zero: Did you mean to dial '0' for the operator?

## System check (system_text)
1. system_check.all_good: system-check: all good - {checked} things checked (settings, chapters, songs).
2. system_check.to_fix: system-check: {problems} to fix ({checked} things checked):
3. system_check.words_left: {n} texts in the settings files, {allowed} allowed - put the new ones in a topic-cluster: {paths}

## System status (system_text)
1. system_status.admin_pages:   admin pages: {n} open - keep one (visitor pages can be many)
2. system_status.model_cold:   language model: {model} not loaded (cold)
3. system_status.model_none:   language model: no endpoint/model in the knowledge settings
4. system_status.model_warm:   language model: {model} loaded (warm)
5. system_status.page_away:   chat page: away
6. system_status.page_here:   chat page: here
7. system_status.run_going:   run: {run} going
8. system_status.run_none:   run: none
9. system_status.warmup_done:   warm-up: done
10. system_status.warmup_going:   warm-up: going - lines wait for LLM Ready

## Voices report (system_text)
1. voices_report.head: Voice files, past {period} (report only - nothing moves; plays counted since {since}):

## Most asked questions report (system_text)
1. asked_report.head: Most asked, past {period} (counted since {since}):
2. asked_report.none: Most asked, past {period}: no questions counted yet.
3. asked_report.line: {n}x  {what}
4. asked_report.self: {who} - the job and the name
5. asked_report.no_card: NO CARD YET - a topic to write

## Robots off (system_text)
1. robots_off.now: Robots off: {state}. system-robots-off on|off switches it.
2. robots_off.how: system-robots-off on|off - on: nothing reaches the Brobots; their says play on the page in their numpad voices, says and animations captured
3. robots_off.switched: Robots off: {state}.
4. robots_off.not_saved: system-robots-off: not saved - {error}

## Run check (system_text)
1. run_check.how: system-run-check off|on|replay - off: the sound off (robots off, the page muted); start any run; on: the sound back, its chat lines saved; replay: plays them again at normal volume.
2. run_check.off: Run check: sound off - robots off and the page muted. Start any run; system-run-check on when it's done.
3. run_check.not_off: The run check's sound isn't off - system-run-check off first.
4. run_check.on: Run check: sound on - {lines} chat lines saved. system-run-check replay plays them at normal volume.
5. run_check.not_saved: system-run-check: not saved - {error}
6. run_check.still_off: The run check's sound is still off - system-run-check on first.
7. run_check.nothing: No run check saved yet - system-run-check off, then a run, then on.
8. run_check.replay: Replaying the run check: {lines} chat lines, at normal volume.

## System alias (system_text)
1. system_alias.list_title: The terminal's aliases, from their cards (✓ = system-alias <name> runs it here):
2. system_alias.chat_mark: ✓
3. system_alias.unknown: system-alias: no card names {name} - system-alias alone lists them.
4. system_alias.terminal_only: {name} runs in the terminal only ({card}) - it asks questions or restarts Wire-Pod.
5. system_alias.run_going: system-alias {name}: a run is going - try again after it.
6. system_alias.bad_arg: system-alias: {arg} - letters, digits, dots and dashes only.
7. system_alias.ran: {name}:
