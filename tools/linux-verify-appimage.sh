#!/usr/bin/env bash
# 实机验证 AppImage：在 Xvfb :99 + Openbox 下启动，确认桌宠窗口能映射出来。
set -u
export DISPLAY=:99
export LIBGL_ALWAYS_SOFTWARE=1
export WEBKIT_DISABLE_SANDBOX_THIS_IS_DANGEROUS=1
ROOT=/mnt/c/Users/shenliuyu/codearts/2026-12-13-18-28-13/repo
APPIMAGE="$ROOT/dist/dafeiyu-pet_1.6.0_amd64.AppImage"

pkill -x dafeiyu-pet 2>/dev/null
pkill -x dafeiyu-pet-lin 2>/dev/null
sleep 1
chmod +x "$APPIMAGE"

cd /root
setsid env APPIMAGE_EXTRACT_AND_RUN=1 "$APPIMAGE" --no-confirm </dev/null >/root/verify-appimage.out 2>&1 &
sleep 12

ID="$(xdotool search --name '大肥鱼' | head -1)"
echo "APPID=$ID"
if [ -n "$ID" ]; then
  xwininfo -id "$ID" | grep -E 'Map State|Width:|Height:'
  echo PASS
else
  echo FAIL
  tail -25 /root/verify-appimage.out
fi

pkill -x dafeiyu-pet 2>/dev/null
pkill -x dafeiyu-pet-lin 2>/dev/null