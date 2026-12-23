#!/bin/bash
# Finds the T95 (t95-1 or t95-2) on the home network: every device with a login door, asked its name
# with the Jetson's key.
net=$(ip -4 route | awk '/default/ {print $3; exit}' | cut -d. -f1-3)
for i in $(seq 2 254); do (timeout 1 bash -c "</dev/tcp/$net.$i/22" 2>/dev/null && echo $i) & done 2>/dev/null | sort -n > /tmp/t95_find.$$
wait 2>/dev/null
found=0
for i in $(cat /tmp/t95_find.$$); do
  n=$(timeout 6 ssh -n -o BatchMode=yes -o ConnectTimeout=4 -o StrictHostKeyChecking=accept-new root@$net.$i hostname 2>/dev/null)
  case "$n" in t95*) echo "FOUND $n at $net.$i - ssh root@$net.$i"; found=1 ;; esac
done
rm -f /tmp/t95_find.$$
[ $found = 1 ] || echo "No T95 on the network yet - check its cable and the lights on its network jack"
