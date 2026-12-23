# Alias library (copy)

- **words:** alias library, terminal aliases
- **summary:** A copy of GOPOD's terminal alias library.

---

A copy of GOPOD's terminal alias library. The live one is `~/.gopod_alias_lib/`, loaded from
`~/.bash_aliases`. Each alias has its card in [alias_play_studio/](../../alias_play_studio/).

## Files

- `brobots.sh` - GOPOD's terminal aliases.
- `bash_aliases.sh` - `wpr`, `wps`, `wpq`, `wpu`, `gorepo`: the live one is `~/.bash_aliases`, and it loads `brobots.sh`.
- `phcal_isolate_001.py`, `phcal_apply_001.py` - phcal's tools.
- `robot_pick_001.py`, `tempo_set_001.py` - the robot picker and tempo-set's tool.
- `phcal_config.example.json`, `gopod_audio_config.example.sh` - copy each without `.example`
  into `~/.gopod_alias_lib/` and put in your own values.

## Folders
1. [T95 bridge boxes](t95/README.md)

## Not copied (private)

- `local_config.sh` - this machine's addresses.
- `gopod_audio_config.sh` - this machine's speaker and mic names.
- `phcal_config.json`, `phcal_last.json` - this machine's values and last tuning.

## Take it home

Run `gopod_paths.sh --apply` (it swaps the `/home/goverlord/...` paths for yours, here too), copy this
folder to `~/.gopod_alias_lib/`, and put `bash_aliases.sh`'s lines in your
`~/.bash_aliases`.
