# T95 bridge boxes

- **summary:** The T95 bridge boxes' tools: find a box, copy its card to an image, put the image on another card, and make a copy box 1 or box 2.

---

The T95 bridge boxes' tools. Each Cozmo talks only on its own Wi-Fi, so each gets a T95 box as a
bridge: a USB Wi-Fi stick to the home network (2.4 GHz only - no cable), and its own Wi-Fi, the box's XR819
chip, to its Cozmo. Each saved network is tied to its radio by the USB stick's address, never by wlan0/wlan1 -
those names can swap when a box starts: the home network only on the stick (802-11-wireless.mac-address), the
Cozmo networks on any radio but the stick (802-11-wireless.mac-address-blacklist). The stick's address never
changes, so the box keeps its home address; the XR819 gets a new address each start. A Cozmo release/capture
only touches the XR819. The XR819 stuck (no networks seen, "missed interrupt" in dmesg): `ip link set <its name>
down`, then `up` - the home network stays up. The XR819 driver isn't in the boxes' system: the driver built for it, its fixed source and how to put it
on a box are kept on this machine, in `~/.gopod_alias_lib/t95/wifi/` (README.md there). The live copies are in
`~/.gopod_alias_lib/t95/`; the aliases are `t95find`, `t95make` and `t95write`.

## Files

- `t95_find.sh` - finds the T95 boxes on the home network and asks each its name.
- `t95_image.sh` - `make` copies the T95 card in the Jetson's reader to an image (it only reads the
  card); `write` puts the newest image on the one card in the reader (it erases it, after a YES).
- `t95_card_prep.sh` - a new card in the reader: a backup, the Jetson's key, the box's name.
- `gopod_t95_role.sh` - on the card as `/root/gopod_t95_role.sh`: makes a copy box 1 (Cozmo 1) or
  box 2 (Cozmo 2), with its own identity.
