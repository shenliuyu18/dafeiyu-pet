#!/usr/bin/env bash
# 打包 macOS dmg（需在 macOS 上运行，使用系统自带 hdiutil）。
# 用法：bash tools/package-dmg.sh <app 路径> <版本> [full|lite]
set -euo pipefail

APP="${1:?用法: package-dmg.sh <xxx.app> <版本> [full|lite]}"
VER="${2:?缺少版本号}"
VAR="${3:-full}"

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
NAME="dafeiyu-pet"
[ "$VAR" = "lite" ] && NAME="dafeiyu-pet-lite"

if [ ! -d "$APP" ]; then
  echo "找不到 app: $APP" >&2
  exit 1
fi

# 未做 Developer ID 签名/公证前，至少做一次 ad-hoc 签名，保证 Apple Silicon 能运行
# 并让 codesign 校验通过（首次打开仍需右键 → 打开绕过 Gatekeeper 提示）。
if command -v codesign >/dev/null 2>&1; then
  codesign --force --deep --sign - "$APP"
  codesign --verify --deep --strict "$APP"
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
