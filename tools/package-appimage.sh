#!/usr/bin/env bash
# 打包 Linux AppImage。
# 用法：bash tools/package-appimage.sh <二进制路径> <版本> [full|lite]
set -euo pipefail

BIN="${1:?用法: package-appimage.sh <二进制> <版本> [full|lite]}"
VER="${2:?缺少版本号}"
VAR="${3:-full}"

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
NAME="dafeiyu-pet"
DISPLAY_NAME="大肥鱼桌宠"
[ "$VAR" = "lite" ] && NAME="dafeiyu-pet-lite" && DISPLAY_NAME="大肥鱼桌宠 Lite"

WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT
APPDIR="$WORK/AppDir"
mkdir -p "$APPDIR/usr/bin" "$APPDIR/usr/share/applications" "$APPDIR/usr/share/icons/hicolor/256x256/apps"

install -m 0755 "$BIN" "$APPDIR/usr/bin/$NAME"

cat > "$APPDIR/$NAME.desktop" <<EOF
[Desktop Entry]
Type=Application
Name=$DISPLAY_NAME
Comment=会吃白饭、会摸鱼、会记账的桌面伙伴
Exec=$NAME
Icon=$NAME
Terminal=false
Categories=Utility;
EOF
cp "$APPDIR/$NAME.desktop" "$APPDIR/usr/share/applications/$NAME.desktop"

if [ -f "$ROOT/assets/logo.png" ]; then
  install -m 0644 "$ROOT/assets/logo.png" "$APPDIR/$NAME.png"
  install -m 0644 "$ROOT/assets/logo.png" "$APPDIR/usr/share/icons/hicolor/256x256/apps/$NAME.png"
fi

cat > "$APPDIR/AppRun" <<EOF
#!/bin/sh
HERE=\$(dirname "\$(readlink -f "\$0")")
exec "\$HERE/usr/bin/$NAME" "\$@"
EOF
chmod +x "$APPDIR/AppRun"

TOOL="${APPIMAGETOOL:-/tmp/appimagetool-x86_64.AppImage}"
if [ ! -x "$TOOL" ]; then
  echo "下载 appimagetool..."
  curl -fsSL -o "$TOOL" \
    "https://github.com/AppImage/appimagetool/releases/download/continuous/appimagetool-x86_64.AppImage"
  chmod +x "$TOOL"
fi

mkdir -p "$ROOT/dist"
RUNTIME="${APPIMAGE_RUNTIME:-/tmp/runtime-x86_64}"
RUNTIME_ARG=()
if [ -f "$RUNTIME" ]; then
  RUNTIME_ARG=(--runtime-file "$RUNTIME")
fi
ARCH=x86_64 APPIMAGE_EXTRACT_AND_RUN=1 "$TOOL" --no-appstream "${RUNTIME_ARG[@]}" "$APPDIR" \
  "$ROOT/dist/${NAME}_${VER}_amd64.AppImage"
ls -lh "$ROOT/dist/${NAME}_${VER}_amd64.AppImage"
