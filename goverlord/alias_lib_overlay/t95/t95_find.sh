#!/bin/bash
# Finds the T95 boxes (t95-1, t95-2): every device on the home network with a login door, asked its name
# with the Jetson's key, then each one behind a cable that has its own ssh entry (Host t95-N).
net=$(ip -4 route | awk '/default/ {print $3; exit}' | cut -d. -f1-3)
for i in $(seq 2 254); do (timeout 1 bash -c "</dev/tcp/$net.$i/22" 2>/dev/null && echo $i) & done 2>/dev/null | sort -n > /tmp/t95_find.$$
wait 2>/dev/null
found=0
for i in $(cat /tmp/t95_find.$$); do
  n=$(timeout 6 ssh -n -o BatchMode=yes -o ConnectTimeout=4 -o StrictHostKeyChecking=accept-new root@$net.$i hostname 2>/dev/null)
  case "$n" in t95*) echo "FOUND $n at $net.$i - ssh root@$net.$i"; found=1 ;; esac
done
rm -f /tmp/t95_find.$$
# a T95 behind another box's cable (T95-2 on the laptop's): its ssh entry (Host t95-N in ~/.ssh/config)
for h in $(awk 'tolower($1)=="host" {for (i=2; i<=NF; i++) if ($i ~ /^t95-[0-9]+$/) print $i}' ~/.ssh/config 2>/dev/null); do
  n=$(timeout 15 ssh -n -o BatchMode=yes -o ConnectTimeout=8 "$h" hostname 2>/dev/null)
  case "$n" in t95*) echo "FOUND $n through its cable - ssh $h"; found=1 ;; esac
done
[ $found = 1 ] || echo "No T95 on the network yet - check its cable and the lights on its network jack"
