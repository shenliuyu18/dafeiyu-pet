//go:build linux && !windows

package main

// Linux/X11 全屏自动避让：读 EWMH 判定前台窗口是否全屏。
// 与 macOS 侧同构：500ms 轮询 + 平台无关的滞回状态机 fullscreenHysteresis
// （fullscreen_logic.go），启动时前台已是全屏则不露头；诊断字段与 Windows/macOS 一致。

import (
	"errors"
	"os/exec"
	"strings"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

const linuxFullscreenPollInterval = 500 * time.Millisecond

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

func probeLinuxFullscreen() fullscreenProbe {
	return fullscreenProbe{active: x11ActiveFullscreen(), signal: "x11-ewmh"}
}

// linuxSuppressFullscreenLocked 启动/手动显示时前台已是全屏应用：直接进入隐藏态，不露头。
// 调用方须持有 a.mu。
func (a *App) linuxSuppressFullscreenLocked() {
	a.fsGeneration++
	a.fsHidden = true
	a.fsHiddenAt = time.Now()
	a.fsDecider.suppress()
	if !a.shown && !a.quitting && (a.frontendReady || a.showFallbackDone) {
		a.shown = true
		a.showPending = false
	}
}

// hideWindowForFullscreen 只隐藏窗口，不置手动隐藏标记 a.hidden（与 darwin 的
// darwinSetPetVisible(false) 语义对齐），退出全屏时才能区分「手动隐藏」与「全屏避让」。
func (a *App) hideWindowForFullscreen() {
	if a.ctx != nil {
		runtime.WindowHide(a.ctx)
	}
}

func (a *App) linuxRestoreFromFullscreen() {
	a.mu.Lock()
	if !a.shown || a.quitting || a.hidden || !a.fsHidden {
		a.mu.Unlock()
		return
	}
	a.fsGeneration++
	a.fsHidden = false
	a.fsHiddenAt = time.Time{}
	a.fsDecider.commitRestore(time.Now())
	a.mu.Unlock()
	a.showPetWindow(true)
	a.updateWindowRegion(true)
}

func (a *App) fullscreenLoop() {
	t := time.NewTicker(linuxFullscreenPollInterval)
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
		hidden := a.hidden
		fsHidden := a.fsHidden
		busy := a.panelOpen || a.dragging
		shown := a.shown
		init := a.petInit
		generation := a.fsGeneration
		a.mu.Unlock()

		if !shown || (!init && !fsHidden) {
			continue
		}
		if !enabled {
			if fsHidden && !hidden {
				a.linuxRestoreFromFullscreen()
			}
			a.mu.Lock()
			if a.fsHidden || a.fsDecider.hidden {
				a.fsGeneration++
			}
			a.fsDecider.release()
			a.fsHidden = false
			a.fsHiddenAt = time.Time{}
			a.mu.Unlock()
			continue
		}
		if busy && !fsHidden {
			a.mu.Lock()
			a.fsDecider.pause()
			a.mu.Unlock()
			continue
		}
		probe := probeLinuxFullscreen()
		now := time.Now()
		a.mu.Lock()
		if a.quitting || generation != a.fsGeneration {
			a.mu.Unlock()
			continue
		}
		action := a.fsDecider.step(probe.active, now)
		switch action {
		case fsDecisionHide:
			if !a.hidden && !a.fsHidden {
				a.fsGeneration++
				a.fsDecider.commitHide(now)
				a.fsHidden = true
				a.fsHiddenAt = now
				a.appendFSLocked(fsLogEntry(now, probe, action, "", a.hidden, a.fsHidden))
				a.mu.Unlock()
				crashLog("fs-hide", "signal=x11-ewmh")
				a.hideWindowForFullscreen()
				return
			}
		case fsDecisionRestore:
			a.appendFSLocked(fsLogEntry(now, probe, action, "", a.hidden, a.fsHidden))
			if a.hidden {
				// 手动隐藏期间：只清全屏避让标记，不把桌宠叫出来
				a.fsHidden = false
				a.fsHiddenAt = time.Time{}
				a.fsDecider.commitRestore(now)
				a.mu.Unlock()
				return
			}
			a.mu.Unlock()
			a.linuxRestoreFromFullscreen()
			return
		}
		a.fsHidden = a.fsDecider.hidden
		changed := !a.fsHasLast || a.fsLast != probe.active
		if changed {
			a.appendFSLocked(fsLogEntry(now, probe, fsDecisionNone, "sample", a.hidden, a.fsHidden))
		} else {
			a.fsLast = probe.active
			a.fsHasLast = true
		}
		a.mu.Unlock()
	}
}

// linuxFullscreenTick 把一次探测结果落到窗口状态上（滞回状态机）；从 fullscreenLoop 拆出来便于单测。
func (a *App) linuxFullscreenTick(enabled, active bool) {
	a.linuxFullscreenTickAt(enabled, active, time.Now())
}

func (a *App) linuxFullscreenTickAt(enabled, active bool, now time.Time) {
	a.mu.Lock()
	if a.quitting {
		a.mu.Unlock()
		return
	}
	hidden := a.hidden
	fsHidden := a.fsHidden
	busy := a.panelOpen || a.dragging
	a.mu.Unlock()

	if !enabled {
		if fsHidden && !hidden {
			a.linuxRestoreFromFullscreen()
		}
		a.mu.Lock()
		if a.fsHidden || a.fsDecider.hidden {
			a.fsGeneration++
		}
		a.fsDecider.release()
		a.fsHidden = false
		a.fsHiddenAt = time.Time{}
		a.mu.Unlock()
		return
	}
	if busy && !fsHidden {
		a.mu.Lock()
		a.fsDecider.pause()
		a.mu.Unlock()
		return
	}
	probe := fullscreenProbe{active: active, signal: "x11-ewmh"}
	a.mu.Lock()
	if a.quitting {
		a.mu.Unlock()
		return
	}
	action := a.fsDecider.step(active, now)
	switch action {
	case fsDecisionHide:
		if !a.hidden && !a.fsHidden {
			a.fsGeneration++
			a.fsDecider.commitHide(now)
			a.fsHidden = true
			a.fsHiddenAt = now
			a.appendFSLocked(fsLogEntry(now, probe, action, "", a.hidden, a.fsHidden))
			a.mu.Unlock()
			crashLog("fs-hide", "signal=x11-ewmh")
			a.hideWindowForFullscreen()
			return
		}
	case fsDecisionRestore:
		a.appendFSLocked(fsLogEntry(now, probe, action, "", a.hidden, a.fsHidden))
		if a.hidden {
			a.fsHidden = false
			a.fsHiddenAt = time.Time{}
			a.fsDecider.commitRestore(now)
			a.mu.Unlock()
			return
		}
		a.mu.Unlock()
		a.linuxRestoreFromFullscreen()
		return
	}
	a.fsHidden = a.fsDecider.hidden
	changed := !a.fsHasLast || a.fsLast != active
	if changed {
		a.appendFSLocked(fsLogEntry(now, probe, fsDecisionNone, "sample", a.hidden, a.fsHidden))
	} else {
		a.fsLast = active
		a.fsHasLast = true
	}
	a.mu.Unlock()
}

// FullscreenDiagnostics 返回 Linux 全屏避让的真实状态（与 darwin/windows 同结构）。
func (a *App) FullscreenDiagnostics() map[string]interface{} {
	enabled := a.fullscreenEnabled()
	now := time.Now()
	a.mu.Lock()
	entries := make([]map[string]interface{}, len(a.fsLog))
	copy(entries, a.fsLog)
	hidden, fsHidden, panel, dragging := a.hidden, a.fsHidden, a.panelOpen, a.dragging
	decider := a.fsDecider
	active := a.fsHasLast && a.fsLast
	a.mu.Unlock()
	decider.normalize()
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
		"hits":           decider.hits,
		"clears":         decider.clears,
		"confirmTicks":   decider.confirmTicks,
		"clearTicks":     decider.clearTicks,
		"restoreDelayMs": decider.restoreDelay.Milliseconds(),
		"rehideDelayMs":  decider.rehideDelay.Milliseconds(),
		"checkedAt":      now.Format("15:04:05"),
		"entries":        entries,
	}
}

// 以下三个名字只在 platform_other.go 的 darwin 分支里被调用（运行时守卫），
// 但 Go 编译期仍要求符号存在，Linux 侧给空实现。
func probeDarwinFullscreen() fullscreenProbe   { return fullscreenProbe{} }
func darwinSetPetVisible(visible bool)         {}
func (a *App) darwinSuppressFullscreenLocked() {}
