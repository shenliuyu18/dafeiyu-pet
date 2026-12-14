#!/usr/bin/env bash
# 验证 Linux 逐像素点击穿透：读取桌宠窗口的 ShapeInput 输入区域。
# 启动问候气泡/面板打开时会临时整窗可交互，因此轮询到普通状态再判定：
# 输入区域为「小于整窗的若干矩形」即说明透明区已从输入区域剔除（可点穿）。
set -u
export DISPLAY=:99
export LIBGL_ALWAYS_SOFTWARE=1
export WEBKIT_DISABLE_SANDBOX_THIS_IS_DANGEROUS=1
APP=/root/dafeiyu-pet-linux
ROOT=/mnt/c/Users/shenliuyu/codearts/2026-12-13-18-28-13/repo

pkill -x dafeiyu-pet-lin 2>/dev/null
sleep 1

gcc -o /tmp/xinputshape "$ROOT/tools/xinputshape.c" -lX11 -lXext 2>&1 | head -5

cd /root
setsid "$APP" --no-confirm </dev/null >/root/verify-ct.out 2>&1 &
sleep 8

APPID="$(xdotool search --name '大肥鱼' | head -1)"
echo "APPID=$APPID"
if [ -z "$APPID" ]; then echo "FAIL: no app window"; tail -20 /root/verify-ct.out; exit 1; fi
xwininfo -id "$APPID" | grep -E 'Width:|Height:'

OK=0
for i in $(seq 1 20); do
  OUT="$(/tmp/xinputshape "$APPID")"
  RECTS="$(printf '%s\n' "$OUT" | sed -n 's/^RECTS=//p')"
  AREA="$(printf '%s\n' "$OUT" | sed -n 's/^AREA=//p')"
  echo "try $i: RECTS=$RECTS AREA=$AREA"
  if [ -n "$RECTS" ] && [ "$RECTS" -ge 1 ] && [ -n "$AREA" ] && [ "$AREA" -lt 400000 ]; then
    printf '%s\n' "$OUT"
    OK=1
    break
  fi
  sleep 1
done

[ "$OK" = "1" ] && echo PASS || echo FAIL
pkill -x dafeiyu-pet-lin 2>/dev/null