#!/bin/sh
# Makes this T95 box 1 (Cozmo 1, white: Wi-Fi entry cozmo-white, Cozmo_549903) or box 2 (Cozmo 2, silver:
# cozmo-silver, Cozmo_0414EB).
# Run once on a fresh copy of the card:  sh /root/gopod_t95_role.sh 1   (or 2)
case "$1" in
  1) name=t95-1; mine=cozmo-white; other=cozmo-silver ;;
  2) name=t95-2; mine=cozmo-silver; other=cozmo-white ;;
  *) echo "say 1 or 2"; exit 1 ;;
esac
if [ "$(hostname)" != "$name" ]; then  # a fresh copy: its own identity, so two boxes do not clash
  rm -f /etc/machine-id /var/lib/dbus/machine-id; systemd-machine-id-setup >/dev/null
  rm -f /etc/ssh/ssh_host_*; ssh-keygen -A >/dev/null
fi
hostnamectl set-hostname "$name"
sed -i "s/\bt95-[0-9]\b/$name/g; s/\barmbian\b/$name/g" /etc/hosts
grep -q "$name" /etc/hosts || echo "127.0.1.1 $name" >> /etc/hosts
nmcli con modify "$mine" connection.autoconnect yes 802-11-wireless.powersave 2 2>/dev/null || echo "$mine Wi-Fi not saved on this card"
nmcli con modify "$other" connection.autoconnect no 2>/dev/null
nmcli con up "$mine" >/dev/null 2>&1
echo "This box is $name, on $mine"
