//go:build linux && !windows

package main

// Linux/X11 全屏自动避让：读 EWMH 判定前台窗口是否全屏。
// （Linux 仍用简化版轮询，不接 fullscreenHysteresis；macOS 见 fullscreen_darwin.go。）

import (
	"os/exec"
	"strings"
	"time"
)

// x11ActiveFullscreen 读取 EWMH 前台窗口是否处于全屏（Linux/X11）。
func x11ActiveFullscreen() bool {
	out, err := exec.Command("xprop", "-root", "_NET_ACTIVE_WINDOW").Output()
	if err != nil {
		return false
	}
	s := string(out)
	i := strings.Index(s, "#")
	if i < 0 {
		return false
	}
	id := strings.TrimSpace(s[i+1:])
	if id == "" || id == "0x0" {
		return false
	}
	st, err := exec.Command("xprop", "-id", id, "_NET_WM_STATE").Output()
	if err != nil {
		return false
	}
	return strings.Contains(string(st), "_NET_WM_STATE_FULLSCREEN")
}

func (a *App) restoreFromFullscreen() {
	a.mu.Lock()
	was := a.fsHidden
	a.fsHidden = false
	a.mu.Unlock()
	if was {
		a.showPetWindow(true)
	}
}

func (a *App) fullscreenLoop() {
	t := time.NewTicker(time.Second)
	defer t.Stop()
	for range t.C {
		a.mu.Lock()
		if a.quitting {
			a.mu.Unlock()
			return
		}
		enabled := true
		if a.state != nil {
			enabled = boolv(a.state["fullscreenHide"], true)
		}
		hidden := a.fsHidden
		busy := a.panelOpen || a.dragging
		a.mu.Unlock()
		if !enabled {
			if hidden {
				a.restoreFromFullscreen()
			}
			continue
		}
		if x11ActiveFullscreen() {
			if !hidden && !busy {
				a.mu.Lock()
				a.fsHidden = true
				a.mu.Unlock()
				a.hideWindow()
			}
		} else if hidden {
			a.restoreFromFullscreen()
		}
	}
}

func (a *App) FullscreenDiagnostics() map[string]interface{} {
	return map[string]interface{}{
		"enabled": false, "active": false, "signal": "unsupported",
		"hidden": false, "fsHidden": false,
		"hits": 0, "clears": 0, "confirmTicks": 0, "clearTicks": 0,
		"restoreDelayMs": 0, "rehideDelayMs": 0,
		"entries": []interface{}{},
	}
}

// 以下三个名字只在 platform_other.go 的 darwin 分支里被调用（运行时守卫），
// 但 Go 编译期仍要求符号存在，Linux 侧给空实现。
func probeDarwinFullscreen() fullscreenProbe   { return fullscreenProbe{} }
func darwinSetPetVisible(visible bool)         {}
func (a *App) darwinSuppressFullscreenLocked() {}
