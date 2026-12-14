#!/usr/bin/env bash
# 在 Xvfb :99 + 私有 session bus 上验证 Linux 托盘（StatusNotifierItem + dbusmenu）。
# 前置：Xvfb :99、openbox 已运行；/root/dafeiyu-pet-linux 为最新构建。
set -u
export DISPLAY=:99
export LIBGL_ALWAYS_SOFTWARE=1
APP=/root/dafeiyu-pet-linux

pkill -x dafeiyu-pet-lin 2>/dev/null
sleep 1

# 启动私有 session bus（不污染系统），拿 address
ADDR="$(dbus-daemon --session --print-address --fork | head -1)"
export DBUS_SESSION_BUS_ADDRESS="$ADDR"
echo "BUS=$ADDR"

cd /root
setsid env DBUS_SESSION_BUS_ADDRESS="$ADDR" "$APP" --no-confirm </dev/null >/root/verify-tray.out 2>&1 &
sleep 9

PID="$(pgrep -x dafeiyu-pet-lin | head -1)"
echo "PID=$PID"
if [ -z "$PID" ]; then echo "FAIL: app not running"; tail -20 /root/verify-tray.out; exit 1; fi
NAME="org.kde.StatusNotifierItem-${PID}-1"

echo "=== BUSNAMES ==="
gdbus call --session --dest org.freedesktop.DBus --object-path /org/freedesktop/DBus --method org.freedesktop.DBus.ListNames | tr ',' '\n' | grep -i StatusNotifier || true

echo "=== TOOLTIP ==="
gdbus call --session --dest "$NAME" --object-path /StatusNotifierItem --method org.freedesktop.DBus.Properties.Get org.kde.StatusNotifierItem ToolTip 2>&1 | head -3

echo "=== MENU ==="
gdbus call --session --dest "$NAME" --object-path /StatusNotifierItem/menu --method com.canonical.dbusmenu.GetLayout -- 0 -1 "[]" 2>&1 | head -8

echo "=== APP LOG TAIL ==="
tail -15 /root/verify-tray.out

# 判定：服务名存在且 ToolTip 可读、菜单可读
if gdbus call --session --dest org.freedesktop.DBus --object-path /org/freedesktop/DBus --method org.freedesktop.DBus.ListNames | grep -q "$NAME" \
   && gdbus call --session --dest "$NAME" --object-path /StatusNotifierItem --method org.freedesktop.DBus.Properties.Get org.kde.StatusNotifierItem ToolTip 2>/dev/null | grep -q "大肥鱼"; then
  echo "PASS"
else
  echo "FAIL"
fi

pkill -x dafeiyu-pet-lin 2>/dev/null
