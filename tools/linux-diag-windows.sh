#!/usr/bin/env bash
set -u
export DISPLAY=:99
export LIBGL_ALWAYS_SOFTWARE=1
pkill -x dafeiyu-pet-lin 2>/dev/null
sleep 1
cd /root
setsid /root/dafeiyu-pet-linux --no-confirm </dev/null >/root/diag.out 2>&1 &
sleep 8
echo "=== ACTIVE ==="
xprop -root _NET_ACTIVE_WINDOW
echo "=== IDS ==="
IDS="$(xdotool search --name '大肥鱼')"
echo "$IDS"
for id in $IDS; do
  echo "--- id=$id ---"
  xwininfo -id "$id" | grep -E 'Map State|Absolute upper-left|Width:|Height:'
done
echo "=== WMCTRL ==="
wmctrl -l
echo "=== OUT ==="
tail -20 /root/diag.out
pkill -x dafeiyu-pet-lin 2>/dev/null
echo DONE