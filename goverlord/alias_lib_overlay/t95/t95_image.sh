#!/bin/bash
# T95 card image, run on the Jetson with sudo.
#   sudo bash ~/.gopod_alias_lib/t95/t95_image.sh make            copy the T95 card in the reader to an image
#   sudo bash ~/.gopod_alias_lib/t95/t95_image.sh write          put the newest image on the card in the reader (erases it)
# The image holds the whole Cozmo bridge: both Cozmo Wi-Fi logins, PyCozmo, the helper, full speed,
# the Jetson's key, and /root/gopod_t95_role.sh (run it on a copy: "sh /root/gopod_t95_role.sh 2").
# make only reads the card: its start-up area (first 16 MB) as-is, and the files of BOOT and ROOTFS.
# write rebuilds a card with the same names and IDs, ROOTFS filling the card (8 GB or more).
set -euo pipefail
ME="${SUDO_USER:-$USER}"; DIR="$(getent passwd "$ME" | cut -d: -f6)/t95_images"
[ "$(id -u)" = 0 ] || { echo "Run it with sudo."; exit 1; }
cd /

part() { case "$1" in *[0-9]) echo "${1}p$2" ;; *) echo "$1$2" ;; esac; }  # mmcblk0 -> mmcblk0p2, sda -> sda2

unmount_all() { for p in $(lsblk -lnpo NAME "$1" | tail -n +2); do umount "$p" 2>/dev/null || true; done; }

find_card() {  # the one disk whose part 1 is BOOT and part 2 is ROOTFS
  local found=()
  for d in $(lsblk -dnpo NAME,TYPE | awk '$2=="disk"{print $1}'); do
    case "$d" in /dev/nvme*|/dev/zram*|/dev/loop*) continue ;; esac
    [ "$(blkid -s LABEL -o value "$(part "$d" 1)" 2>/dev/null)" = BOOT ] || continue
    [ "$(blkid -s LABEL -o value "$(part "$d" 2)" 2>/dev/null)" = ROOTFS ] || continue
    found+=("$d")
  done
  [ "${#found[@]}" = 1 ] || { echo "Found ${#found[@]} T95 cards - put exactly one in the reader."; exit 1; }
  echo "${found[0]}"
}

case "${1:-}" in
make)
  card=$(find_card); p1=$(part "$card" 1); p2=$(part "$card" 2)
  echo "T95 card: $card ($(lsblk -dno SIZE "$card"))"
  unmount_all "$card"
  out="$DIR/t95_cozmo_bridge_$(date +%Y%m%d_%H%M)"; mkdir -p "$out"
  m1=$(mktemp -d); m2=$(mktemp -d)
  mount -o ro "$p1" "$m1"; mount -o ro "$p2" "$m2"
  start1=$(cat /sys/class/block/$(basename "$p1")/start)
  echo "Copying the start-up area..."
  dd if="$card" of="$out/boot_area.bin" bs=512 count="$start1" status=none
  echo "Copying BOOT..."
  tar -C "$m1" -cf - . | zstd -T0 -3 -q -o "$out/boot.tar.zst"
  echo "Copying ROOTFS (about 2 GB)..."
  tar -C "$m2" --numeric-owner --xattrs --acls -cf - . | zstd -T0 -3 -q -o "$out/rootfs.tar.zst"
  umount "$m1" "$m2"; rmdir "$m1" "$m2"
  { echo "boot_uuid=$(blkid -s UUID -o value "$p1" | tr -d -)"
    echo "root_uuid=$(blkid -s UUID -o value "$p2")"
    echo "p1_start=$start1"
    echo "p1_size=$(cat /sys/class/block/$(basename "$p1")/size)"
    echo "p2_start=$(cat /sys/class/block/$(basename "$p2")/start)"; } > "$out/card.txt"
  (cd "$out" && sha256sum boot_area.bin boot.tar.zst rootfs.tar.zst > sha256.txt)
  chown -R "$ME:" "$out"
  echo "IMAGE_OK $out ($(du -sh "$out" | cut -f1)) - the card was only read, not changed"
  ;;
write)
  card="${2:-}"
  if [ -z "$card" ]; then  # the one card in a reader (removable), never the Jetson's own drive
    mapfile -t cards < <(lsblk -dnpo NAME,RM,TYPE | awk '$2==1 && $3=="disk"{print $1}' | grep -v '^/dev/nvme')
    [ "${#cards[@]}" = 1 ] || { echo "Found ${#cards[@]} cards in readers - leave in only the one to write."; exit 1; }
    card="${cards[0]}"
  fi
  [ -b "$card" ] || { echo "No card at $card."; exit 1; }
  case "$card" in /dev/nvme*) echo "That's the Jetson's own drive - no."; exit 1 ;; esac
  findmnt -no SOURCE / | grep -q "^$card" && { echo "That's the Jetson's own drive - no."; exit 1; }
  img=$(ls -dt "$DIR"/t95_cozmo_bridge_*/ 2>/dev/null | head -1); img=${img%/}
  [ -n "$img" ] && [ -f "$img/card.txt" ] || { echo "No image yet - run make first."; exit 1; }
  (cd "$img" && sha256sum -c --quiet sha256.txt) || { echo "The image is damaged - make it again."; exit 1; }
  . "$img/card.txt"
  echo "This ERASES $card: $(lsblk -dno SIZE,MODEL "$card")"
  echo "and puts $img on it."
  read -r -p "Type YES to go: " ok; [ "$ok" = YES ] || { echo "Stopped, nothing written."; exit 1; }
  unmount_all "$card"
  dd if="$img/boot_area.bin" of="$card" bs=512 conv=fsync status=none
  printf 'label: dos\nstart=%s, size=%s, type=c\nstart=%s, type=83\n' "$p1_start" "$p1_size" "$p2_start" \
    | sfdisk -q --wipe never --wipe-partitions always "$card" >/dev/null
  partprobe "$card"; sleep 2; unmount_all "$card"
  p1=$(part "$card" 1); p2=$(part "$card" 2)
  mkfs.vfat -F 32 -n BOOT -i "$boot_uuid" "$p1" >/dev/null
  mkfs.ext4 -q -F -L ROOTFS -U "$root_uuid" "$p2"
  m1=$(mktemp -d); m2=$(mktemp -d); mount "$p1" "$m1"; mount "$p2" "$m2"
  echo "Writing BOOT..."; zstd -dc "$img/boot.tar.zst" | tar -C "$m1" --no-same-owner -xf - 2>/dev/null || true
  echo "Writing ROOTFS..."; zstd -dc "$img/rootfs.tar.zst" | tar -C "$m2" --numeric-owner --xattrs --acls -xpf -
  sync; umount "$m1" "$m2"; rmdir "$m1" "$m2"
  echo "WRITE_OK $card - put it in the T95, boot, then: ssh root@<its address> sh /root/gopod_t95_role.sh 2"
  ;;
*) sed -n 2,7p "$0" ;;
esac
