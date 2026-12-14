#!/usr/bin/env bash
# 验证 Linux 多开：两只实例、两个槽位、单一托盘、回环 HTTP IPC、主实例退出后托盘接管。
set -u
export DISPLAY=:99
export LIBGL_ALWAYS_SOFTWARE=1
export WEBKIT_DISABLE_SANDBOX_THIS_IS_DANGEROUS=1
APP=/root/dafeiyu-pet-linux

pkill -x dafeiyu-pet-lin 2>/dev/null
sleep 1
rm -rf /root/.config/dafeiyu* /root/.config/大肥鱼* 2>/dev/null
ADDR="$(dbus-daemon --session --print-address --fork | head -1)"
export DBUS_SESSION_BUS_ADDRESS="$ADDR"
echo "BUS=$ADDR"

cd /root
setsid env DBUS_SESSION_BUS_ADDRESS="$ADDR" "$APP" --no-confirm </dev/null >/root/m1.out 2>&1 &
sleep 7
setsid env DBUS_SESSION_BUS_ADDRESS="$ADDR" "$APP" --no-confirm </dev/null >/root/m2.out 2>&1 &
sleep 7

echo "=== WINDOWS ==="
xdotool search --name '大肥鱼' | wc -l

echo "=== ENDPOINTS ==="
EPDIR="$(dirname "$(find /root -name 'slot-*.json' 2>/dev/null | head -1)")"
echo "EPDIR=$EPDIR"
ls "$EPDIR" 2>/dev/null
for f in "$EPDIR"/slot-*.json; do echo "$f: $(cat "$f")"; done

echo "=== TRAY NAMES ==="
gdbus call --session --dest org.freedesktop.DBus --object-path /org/freedesktop/DBus \
  --method org.freedesktop.DBus.ListNames | tr ',' '\n' | grep -c StatusNotifierItem

echo "=== IPC PING ==="
for f in "$EPDIR"/slot-*.json; do
  python3 - "$f" <<'PY'
import json,sys,urllib.request
ep=json.load(open(sys.argv[1]))
req=urllib.request.Request(f"http://127.0.0.1:{ep['port']}/ping", data=b"", headers={"X-Pet-Token":ep["token"]}, method="POST")
print(ep["slot"], urllib.request.urlopen(req, timeout=3).read().decode())
PY
done

# 记录主实例（启动最早的槽位），让它退出，检查托盘接管
LEADER_SLOT="$(python3 - "$EPDIR" <<'PY'
import glob,json,sys
eps=[json.load(open(f)) for f in glob.glob(sys.argv[1]+"/slot-*.json")]
eps.sort(key=lambda e:e["startedAt"])
print(eps[0]["slot"] if eps else "")
PY
)"
echo "LEADER_SLOT=$LEADER_SLOT"
P55="$(cat "$EPDIR/slot-$LEADER_SLOT.json")"
python3 - "$EPDIR/slot-$LEADER_SLOT.json" <<'PY'
import json,sys,urllib.request
ep=json.load(open(sys.argv[1]))
req=urllib.request.Request(f"http://127.0.0.1:{ep['port']}/quit", data=b"", headers={"X-Pet-Token":ep["token"]}, method="POST")
print(urllib.request.urlopen(req, timeout=3).read().decode())
PY
sleep 6

echo "=== AFTER LEADER QUIT ==="
echo "windows=$(xdotool search --name '大肥鱼' | wc -l)"
echo "trays=$(gdbus call --session --dest org.freedesktop.DBus --object-path /org/freedesktop/DBus --method org.freedesktop.DBus.ListNames | tr ',' '\n' | grep -c StatusNotifierItem)"

OK=1
[ "$(xdotool search --name '大肥鱼' | wc -l)" -ge 1 ] || OK=0
[ "$(gdbus call --session --dest org.freedesktop.DBus --object-path /org/freedesktop/DBus --method org.freedesktop.DBus.ListNames | tr ',' '\n' | grep -c StatusNotifierItem)" -ge 1 ] || OK=0
[ "$OK" = 1 ] && echo PASS || echo FAIL

pkill -x dafeiyu-pet-lin 2>/dev/null