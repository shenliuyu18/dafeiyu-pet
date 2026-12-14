#!/usr/bin/env bash
# 打包 macOS dmg（需在 macOS 上运行，使用系统自带 hdiutil）。
# 用法：bash tools/package-dmg.sh <app 路径> <版本>
set -euo pipefail

APP="${1:?用法: package-dmg.sh <xxx.app> <版本>}"
VER="${2:?缺少版本号}"

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
NAME="dafeiyu-pet"

if [ ! -d "$APP" ]; then
  echo "找不到 app: $APP" >&2
  exit 1
fi

STAGE="$(mktemp -d)"
trap 'rm -rf "$STAGE"' EXIT
cp -R "$APP" "$STAGE/"
ln -s /Applications "$STAGE/Applications"

mkdir -p "$ROOT/dist"
DMG="$ROOT/dist/${NAME}_${VER}_universal.dmg"
rm -f "$DMG"
hdiutil create -volname "大肥鱼桌宠" -srcfolder "$STAGE" -ov -format UDZO "$DMG"
ls -lh "$DMG"
