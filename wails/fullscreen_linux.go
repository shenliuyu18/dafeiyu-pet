//go:build linux && !windows

package main

// Linux/X11 全屏自动避让：读 EWMH 判定前台窗口是否全屏。
// （Linux 仍用简化版轮询，不接 fullscreenHysteresis；macOS 见 fullscreen_darwin.go。）

import (
	"errors"
	"os/exec"
	"strings"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// xpropUnavailableLogged 保证「xprop 缺失」日志只打一次，避免每秒轮询刷屏。
var xpropUnavailableLogged atomic.Bool

// runXprop 执行 xprop；命令无法启动（通常是没装 x11-utils）时记一次日志。
// deb 已声明 x11-utils 依赖，但 AppImage 无法声明，只能运行期提示。
func runXprop(args ...string) ([]byte, error) {
	out, err := exec.Command("xprop", args...).Output()
	if err != nil {
		var execErr *exec.Error
		if errors.As(err, &execErr) && xpropUnavailableLogged.CompareAndSwap(false, true) {
			crashLog("fs-probe", "未找到 xprop（需安装 x11-utils）：全屏自动避让不可用")
		}
		return nil, err
	}
	return out, nil
}

// x11ActiveFullscreen 读取 EWMH 前台窗口是否处于全屏（Linux/X11）。
func x11ActiveFullscreen() bool {
	out, err := runXprop("-root", "_NET_ACTIVE_WINDOW")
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
	st, err := runXprop("-id", id, "_NET_WM_STATE")
	if err != nil {
		return false
	}
	return strings.Contains(string(st), "_NET_WM_STATE_FULLSCREEN")
}

// hideWindowForFullscreen 只隐藏窗口，不置手动隐藏标记 a.hidden（与 darwin 的
// darwinSetPetVisible(false) 语义对齐），退出全屏时才能区分「手动隐藏」与「全屏避让」。
func (a *App) hideWindowForFullscreen() {
	if a.ctx != nil {
		runtime.WindowHide(a.ctx)
	}
}

func (a *App) restoreFromFullscreen() {
	a.mu.Lock()
	was := a.fsHidden
	manual := a.hidden
	a.fsHidden = false
	a.mu.Unlock()
	// 手动隐藏状态下只清 fsHidden 标记、不 show 窗口（与 fullscreen_darwin.go 对齐）
	if was && !manual {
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
		a.mu.Unlock()
		active := false
		if enabled {
			active = x11ActiveFullscreen()
		}
		a.linuxFullscreenTick(enabled, active)
	}
}

// linuxFullscreenTick 把一次探测结果落到窗口状态上；从 fullscreenLoop 拆出来便于单测。
func (a *App) linuxFullscreenTick(enabled, active bool) {
	a.mu.Lock()
	if a.quitting {
		a.mu.Unlock()
		return
	}
	if enabled {
		// 存一份最近一次探测结果，FullscreenDiagnostics 直接读
		a.fsLast = active
		a.fsHasLast = true
	}
	fsHidden := a.fsHidden
	manualHidden := a.hidden
	busy := a.panelOpen || a.dragging
	a.mu.Unlock()

	if !enabled {
		if fsHidden {
			a.restoreFromFullscreen()
		}
		return
	}
	if active {
		// 手动隐藏期间不置 fsHidden=true，避免状态不一致、退出全屏后被复活
		if !fsHidden && !manualHidden && !busy {
			a.mu.Lock()
			a.fsHidden = true
			a.mu.Unlock()
			a.hideWindowForFullscreen()
		}
	} else if fsHidden {
		a.restoreFromFullscreen()
	}
}

// FullscreenDiagnostics 返回 Linux 全屏避让的真实状态（与 darwin/windows 同结构）。
func (a *App) FullscreenDiagnostics() map[string]interface{} {
	enabled := a.fullscreenEnabled()
	now := time.Now()
	a.mu.Lock()
	entries := make([]map[string]interface{}, len(a.fsLog))
	copy(entries, a.fsLog)
	hidden, fsHidden, panel, dragging := a.hidden, a.fsHidden, a.panelOpen, a.dragging
	active := a.fsHasLast && a.fsLast
	a.mu.Unlock()
	return map[string]interface{}{
		"enabled":        enabled,
		"active":         active,
		"signal":         "x11-ewmh",
		"class":          "",
		"rect":           "",
		"hidden":         hidden,
		"fsHidden":       fsHidden,
		"panelOpen":      panel,
		"dragging":       dragging,
		"hits":           0,
		"clears":         0,
		"confirmTicks":   1,
		"clearTicks":     1,
		"restoreDelayMs": 0,
		"rehideDelayMs":  0,
		"checkedAt":      now.Format("15:04:05"),
		"entries":        entries,
	}
}

// 以下三个名字只在 platform_other.go 的 darwin 分支里被调用（运行时守卫），
// 但 Go 编译期仍要求符号存在，Linux 侧给空实现。
func probeDarwinFullscreen() fullscreenProbe   { return fullscreenProbe{} }
func darwinSetPetVisible(visible bool)         {}
func (a *App) darwinSuppressFullscreenLocked() {}
