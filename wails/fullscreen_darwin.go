//go:build darwin && !windows

package main

// macOS 全屏自动避让：前台应用有窗口铺满整块显示器时把桌宠藏起来，退出全屏后恢复。
// 探测用 CGWindowList（只读 bounds/layer/PID，不读窗口标题，不触发屏幕录制权限），
// 滞回状态机复用平台无关的 fullscreenHysteresis（fullscreen_logic.go）。

/*
#cgo LDFLAGS: -framework Cocoa -framework ApplicationServices
#include "region_darwin.h"
*/
import "C"

import (
	"encoding/json"
	"fmt"
	"time"
	"unsafe"
)

const darwinFullscreenPollInterval = 500 * time.Millisecond

func probeDarwinFullscreen() fullscreenProbe {
	buf := make([]byte, 512)
	n := C.dafeiyu_darwin_fullscreen_probe((*C.char)(unsafe.Pointer(&buf[0])), C.int(len(buf)))
	if n <= 0 {
		return fullscreenProbe{signal: "probe-failed"}
	}
	var raw struct {
		Active int    `json:"active"`
		Signal string `json:"signal"`
		Class  string `json:"class"`
		Rect   string `json:"rect"`
	}
	if json.Unmarshal([]byte(string(buf[:n])), &raw) != nil {
		return fullscreenProbe{signal: "probe-parse-failed"}
	}
	return fullscreenProbe{active: raw.Active == 1, signal: raw.Signal, class: raw.Class, rect: raw.Rect}
}

// darwinSetPetVisible 用 orderFront/orderOut 显示或隐藏窗口，不激活应用、不抢前台焦点。
func darwinSetPetVisible(visible bool) {
	v := C.int(0)
	if visible {
		v = C.int(1)
	}
	C.dafeiyu_darwin_window_set_visible(v)
}

// darwinSuppressFullscreenLocked 启动时前台已是全屏应用：直接进入隐藏态，不露头。
// 调用方须持有 a.mu。
func (a *App) darwinSuppressFullscreenLocked() {
	a.fsGeneration++
	a.fsHidden = true
	a.fsHiddenAt = time.Now()
	a.fsDecider.suppress()
	if !a.shown && !a.quitting && (a.frontendReady || a.showFallbackDone) {
		a.shown = true
		a.showPending = false
	}
}

func (a *App) darwinRestoreFromFullscreen() {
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
	darwinSetPetVisible(true)
	a.updateWindowRegion(true)
}

func (a *App) fullscreenLoop() {
	t := time.NewTicker(darwinFullscreenPollInterval)
	defer t.Stop()
	for range t.C {
		a.mu.Lock()
		if a.quitting {
			a.mu.Unlock()
			return
		}
		// 注意：不能在锁内调用 fullscreenEnabled()——它走 get() 会再次 Lock a.mu。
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
				a.darwinRestoreFromFullscreen()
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
		// 面板打开 / 拖拽中：用户正在操作，先不判定。
		if busy && !fsHidden {
			a.mu.Lock()
			a.fsDecider.pause()
			a.mu.Unlock()
			continue
		}
		probe := probeDarwinFullscreen()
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
				crashLog("fs-hide", fmt.Sprintf("signal=%s class=%s rect=%s", probe.signal, probe.class, probe.rect))
				// 只 orderOut，不激活任何东西；恢复时同样只 orderFront。
				darwinSetPetVisible(false)
				return
			}
		case fsDecisionRestore:
			show := !a.hidden
			a.appendFSLocked(fsLogEntry(now, probe, action, "", a.hidden, a.fsHidden))
			a.mu.Unlock()
			if show {
				a.darwinRestoreFromFullscreen()
			}
			return
		}
		a.fsHidden = a.fsDecider.hidden
		changed := !a.fsHasLast || a.fsLast != probe.active
		a.fsLast = probe.active
		a.fsHasLast = true
		if changed {
			a.appendFSLocked(fsLogEntry(now, probe, fsDecisionNone, "sample", a.hidden, a.fsHidden))
		}
		a.mu.Unlock()
	}
}

// FullscreenDiagnostics 返回全屏避让的当前状态与最近判定记录（与 Windows 同结构）。
func (a *App) FullscreenDiagnostics() map[string]interface{} {
	enabled := a.fullscreenEnabled()
	probe := probeDarwinFullscreen()
	now := time.Now()

	a.mu.Lock()
	entries := make([]map[string]interface{}, len(a.fsLog))
	copy(entries, a.fsLog)
	hidden, fsHidden, panel, dragging := a.hidden, a.fsHidden, a.panelOpen, a.dragging
	decider := a.fsDecider
	a.mu.Unlock()
	decider.normalize()

	return map[string]interface{}{
		"enabled":        enabled,
		"active":         probe.active,
		"signal":         probe.signal,
		"class":          probe.class,
		"rect":           probe.rect,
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
