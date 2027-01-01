#!/bin/bash
# T95 card, in a card reader on the Jetson (BOOT + ROOTFS mounted under /media/goverlord):
# 1. a backup of everything on the card (files only), 2. the Jetson's key for root, 3. the box's name.
# Usage: sudo bash t95_card_prep.sh <name>   (e.g. t95-1)
set -euo pipefail
NAME="${1:?give the box a name, e.g. t95-1}"
R=/media/goverlord/ROOTFS
DEV=$(findmnt -n -o SOURCE "$R" | sed 's/[0-9]*$//')
[ -b "$DEV" ] || { echo "no T95 card found at $R"; exit 1; }
ME="${SUDO_USER:-$USER}"; MY_HOME="$(getent passwd "$ME" | cut -d: -f6)"
OUT="$MY_HOME/t95_images"; mkdir -p "$OUT"
IMG="$OUT/${NAME}_backup_$(date +%Y%m%d_%H%M).tar.zst"
echo "1/3 backup: the card's two parts, files only (about 1 GB) -> $IMG"
sync
tar --numeric-owner --xattrs --acls -cpf - -C /media/goverlord BOOT ROOTFS | zstd -T0 -3 -q -o "$IMG"
chown "$ME": "$OUT" "$IMG"
echo "2/3 the Jetson's key for root"
install -d -m 700 "$R/root/.ssh"
KEY=$(cat "$MY_HOME"/.ssh/id_ed25519.pub)
grep -qxF "$KEY" "$R/root/.ssh/authorized_keys" 2>/dev/null || echo "$KEY" >> "$R/root/.ssh/authorized_keys"
chmod 600 "$R/root/.ssh/authorized_keys"
echo "3/3 name: $NAME"
echo "$NAME" > "$R/etc/hostname"
sed -i "s/\barmbian\b/$NAME/g" "$R/etc/hosts"
sync
echo "T95_CARD_READY $NAME - eject it, put it back in the T95, power on with the cable in the modem"
