#!/usr/bin/env bash
# 在 Xvfb :99 + Openbox 上验证 Linux 全屏避让。
# 前置：Xvfb :99、openbox 已运行；/root/dafeiyu-pet-linux 为最新构建。
set -u
export DISPLAY=:99
export LIBGL_ALWAYS_SOFTWARE=1
APP=/root/dafeiyu-pet-linux

pkill -x dafeiyu-pet-lin 2>/dev/null
pkill -f 'xterm -T fstest' 2>/dev/null
sleep 1

cd /root
setsid "$APP" --no-confirm </dev/null >/root/verify-fs.out 2>&1 &
sleep 8

APPID="$(xdotool search --name '大肥鱼' | head -1)"
echo "APPID=$APPID"
if [ -z "$APPID" ]; then echo "FAIL: no app window"; exit 1; fi

before="$(xwininfo -id "$APPID" | grep 'Map State')"
echo "BEFORE=$before"

xterm -T fstest -e sleep 30 >/dev/null 2>&1 &
sleep 2
wmctrl -a fstest
sleep 1
wmctrl -r fstest -b add,fullscreen
echo "SET_FULLSCREEN"
ACT="$(xdotool getactivewindow 2>/dev/null)"
echo "ACTIVE=$ACT"
[ -n "$ACT" ] && xprop -id "$ACT" _NET_WM_STATE
sleep 3
after="$(xwininfo -id "$APPID" | grep 'Map State')"
echo "AFTER_FS=$after"

wmctrl -r fstest -b remove,fullscreen
sleep 3
restored="$(xwininfo -id "$APPID" | grep 'Map State')"
echo "RESTORED=$restored"

pkill -f 'xterm -T fstest' 2>/dev/null
pkill -x dafeiyu-pet-lin 2>/dev/null

if echo "$after" | grep -q 'IsUnMapped' && echo "$restored" | grep -q 'IsViewable'; then
  echo "PASS"
else
  echo "FAIL"
  exit 1
fi
