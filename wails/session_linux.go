//go:build linux && !windows

package main

// Wayland 会话提示：本版本只保证 X11（EWMH/xprop、XShape、xrandr）。
// Wayland 下这些接口失效，启动时一次性提示并允许降级运行（对齐方案文档）。

import (
	"os"
	"path/filepath"
	"strings"
)

func isWaylandSession(sessionType, waylandDisplay, display string) bool {
	if strings.EqualFold(strings.TrimSpace(sessionType), "wayland") {
		return true
	}
	return strings.TrimSpace(waylandDisplay) != "" && strings.TrimSpace(display) == ""
}

func waylandAckPath() string { return filepath.Join(configRootDir(), "wayland-ack") }

func preflightSessionCheck() {
	if !isWaylandSession(os.Getenv("XDG_SESSION_TYPE"), os.Getenv("WAYLAND_DISPLAY"), os.Getenv("DISPLAY")) {
		return
	}
	if _, err := os.Stat(waylandAckPath()); err == nil {
		return
	}
	msg := t3(
		"检测到 Wayland 会话：窗口定位与点击穿透只保证 X11，Wayland 下全屏避让与穿透可能不起作用。仍要运行吗？",
		"Wayland session detected: window positioning and click-through are only guaranteed on X11 and may not work on Wayland. Continue anyway?",
		"Wayland セッションを検出しました：ウィンドウ位置決めとクリック透過は X11 のみ保証され、Wayland では動作しない場合があります。このまま実行しますか？")
	if !confirmBox(msg) {
		os.Exit(0)
	}
	_ = os.MkdirAll(configRootDir(), 0o755)
	_ = os.WriteFile(waylandAckPath(), []byte("1"), 0o644)
	crashLog("wayland", "user chose to continue on Wayland session")
}
