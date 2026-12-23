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

# 失败时发 GitHub annotation：CI 日志经 API 读取会被截断，annotation 能定位到具体命令。
trap 'rc=$?; echo "::error title=package-dmg(${VAR})::exit ${rc} at line ${LINENO}: ${BASH_COMMAND}"; df -h / || true' ERR

echo "[package-dmg] variant=${VAR} app=${APP} version=${VER}"
df -h / || true

if [ ! -d "$APP" ]; then
  echo "找不到 app: $APP" >&2
  echo "同目录内容：" >&2
  ls -la "$(dirname "$APP")" >&2 || true
  exit 1
fi
du -sh "$APP" || true

# 未做 Developer ID 签名/公证前，至少做一次 ad-hoc 签名，保证 Apple Silicon 能运行
# 并让 codesign 校验通过（首次打开仍需右键 → 打开绕过 Gatekeeper 提示）。
if command -v codesign >/dev/null 2>&1; then
  echo "[package-dmg] codesign ad-hoc sign"
  codesign --force --deep --sign - "$APP"
  echo "[package-dmg] codesign verify"
  codesign --verify --deep --strict --verbose=2 "$APP"
fi

STAGE="$(mktemp -d)"
trap 'rm -rf "$STAGE"' EXIT
echo "[package-dmg] staging to ${STAGE}"
# ditto 保留 bundle 元数据/符号链接，比 cp -R 更适合 .app
ditto "$APP" "$STAGE/$(basename "$APP")"
ln -s /Applications "$STAGE/Applications"
du -sh "$STAGE" || true
echo "[package-dmg] stage files: $(find "$STAGE" | wc -l | tr -d ' '), broken symlinks:"
find "$STAGE" -type l ! -exec test -e {} \; -print 2>/dev/null | head -20 || true

mkdir -p "$ROOT/dist"
DMG="$ROOT/dist/${NAME}_${VER}_universal.dmg"
rm -f "$DMG"
# hdiutil -srcfolder 自动估算镜像大小对 Lite 包偏小，写到一半 No space left on device。
# 显式给足：stage 实际占用 +40% +100MB。
STAGE_KB="$(du -sk "$STAGE" | awk '{print $1}')"
SIZE_MB=$(( STAGE_KB * 14 / 10240 + 100 ))
echo "[package-dmg] stage=${STAGE_KB}KB image size=${SIZE_MB}m"
# hdiutil 偶发失败（Resource busy 等）：重试；输出落文件，失败时把尾部发 annotation
# （CI 日志经 API 读取会被截断，annotation 是唯一能定位的通道）。
HDI_LOG="$(mktemp)"
for attempt in 1 2 3; do
  echo "[package-dmg] hdiutil create attempt ${attempt}: ${DMG}"
  if hdiutil create -volname "大肥鱼桌宠" -srcfolder "$STAGE" -ov -size "${SIZE_MB}m" -format UDZO -verbose "$DMG" >"$HDI_LOG" 2>&1; then
    cat "$HDI_LOG"
    break
  fi
  cat "$HDI_LOG"
  if [ "$attempt" = 3 ]; then
    tail_msg="$(tail -c 900 "$HDI_LOG" | tr '\n\r' '  ' | sed 's/%/%25/g')"
    echo "::error title=package-dmg(${VAR})::hdiutil failed: ${tail_msg}"
    df -h / || true
    # 兜底：换 UDBZ 格式再试一次（UDZO 压缩阶段失败时可绕过）
    echo "[package-dmg] fallback: hdiutil create -format UDBZ"
    rm -f "$DMG"
    if hdiutil create -volname "大肥鱼桌宠" -srcfolder "$STAGE" -ov -size "${SIZE_MB}m" -format UDBZ "$DMG" >"$HDI_LOG" 2>&1; then
      cat "$HDI_LOG"
      break
    fi
    cat "$HDI_LOG"
    tail_msg="$(tail -c 900 "$HDI_LOG" | tr '\n\r' '  ' | sed 's/%/%25/g')"
    echo "::error title=package-dmg(${VAR})::hdiutil UDBZ fallback failed: ${tail_msg}"
    exit 1
  fi
  rm -f "$DMG"
  sleep 5
done
rm -f "$HDI_LOG"
ls -lh "$DMG"
df -h / || true
