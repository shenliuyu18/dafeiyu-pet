#!/usr/bin/env bash
# 验证 Linux 密钥加密：私有 session bus + 解锁的 gnome-keyring + 单元测试。
set -u
ADDR="$(dbus-daemon --session --print-address --fork | head -1)"
export DBUS_SESSION_BUS_ADDRESS="$ADDR"
echo "BUS=$ADDR"

# 起一个用固定密码解锁的 keyring（headless 环境无登录会话）
eval "$(printf '%s' 'dafeiyu-test-pass' | gnome-keyring-daemon --unlock --components=secrets 2>/dev/null)"
export DAFEIYU_SECRET_TEST=1

cd /mnt/c/Users/shenliuyu/codearts/2026-12-13-18-28-13/repo/wails
export CGO_ENABLED=1 GOSUMDB=off GOFLAGS=-mod=mod
# 只编译 secret_other.go 与它的测试，避开其它 Windows 专用测试文件的平台依赖
/usr/lib/go-1.26/bin/go test -run TestSecretRoundTrip -count=1 -v secret_other.go secret_other_test.go
RC=$?
echo "TEST_EXIT=$RC"
[ "$RC" = "0" ] && echo PASS || echo FAIL
exit "$RC"
