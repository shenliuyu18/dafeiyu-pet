#!/usr/bin/env bash
# 打包 Linux .deb：node tools/... 不用；直接接收已构建的可执行文件。
# 用法：bash tools/package-linux.sh <二进制路径> <版本> [full|lite]
set -euo pipefail

BIN="${1:?用法: package-linux.sh <二进制> <版本> [full|lite]}"
VER="${2:?缺少版本号}"
VAR="${3:-full}"

NAME="dafeiyu-pet"
[ "$VAR" = "lite" ] && NAME="dafeiyu-pet-lite"

WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT
ROOT="$WORK/root"
mkdir -p "$ROOT/DEBIAN" "$ROOT/usr/bin" "$ROOT/usr/share/applications" "$ROOT/usr/share/icons/hicolor/256x256/apps"

install -m 0755 "$BIN" "$ROOT/usr/bin/$NAME"

cat > "$ROOT/usr/share/applications/$NAME.desktop" <<EOF
[Desktop Entry]
Type=Application
Name=$( [ "$VAR" = "lite" ] && echo "大肥鱼桌宠 Lite" || echo "大肥鱼桌宠" )
Comment=会吃白饭、会摸鱼、会记账的桌面伙伴
Exec=$NAME
Icon=$NAME
Terminal=false
Categories=Utility;
EOF

if [ -f assets/logo.png ]; then
  install -m 0644 assets/logo.png "$ROOT/usr/share/icons/hicolor/256x256/apps/$NAME.png"
fi

cat > "$ROOT/DEBIAN/control" <<EOF
Package: $NAME
Version: $VER
Section: utils
Priority: optional
Architecture: amd64
Maintainer: shenliuyu <shenliuyu18@users.noreply.github.com>
Depends: libgtk-3-0, libwebkit2gtk-4.1-0, gstreamer1.0-plugins-bad, x11-utils, x11-xserver-utils, libnotify-bin, libsecret-tools, zenity | kdialog
Description: 大肥鱼桌宠 (desktop pet)
 A blue fish desktop companion built with Wails + WebKitGTK.
EOF

mkdir -p dist
dpkg-deb --build --root-owner-group "$ROOT" "dist/${NAME}_${VER}_amd64.deb"
ls -lh "dist/${NAME}_${VER}_amd64.deb"