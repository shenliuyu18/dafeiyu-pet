//go:build darwin && !windows

package main

// macOS 的窗口透明与逐像素点击穿透（原生实现见 region_darwin.m / region_darwin.h）。
// Linux 走 X11 ShapeInput（region_linux.go），Windows 走 SetWindowRgn（win32.go）。
//
// 为什么不用 Wails 的 WindowIsTranslucent：它在 macOS 上只是往窗口里叠一层
// NSVisualEffectView（毛玻璃），窗口本身仍不透明（白底），而且没有逐像素穿透。
// 这里直接改 NSWindow：opaque=NO + clearColor + 去掉毛玻璃；穿透用鼠标位置轮询
// 开关 ignoresMouseEvents（WKWebView 没有 X11 ShapeInput 那类输入区域）。

/*
#cgo LDFLAGS: -framework Cocoa -framework ApplicationServices
#include <stdlib.h>
#include "region_darwin.h"
*/
import "C"

import (
	"sync/atomic"
	"time"
	"unsafe"
)

const darwinPointerInterval = 80 * time.Millisecond

// 窗口创建晚于首次 updateWindowRegion 调用：透明化没成功前允许反复重试。
var darwinTransparentDone atomic.Bool
var darwinPointerLoopStarted atomic.Bool
var darwinNoWindowLogged atomic.Bool

// updateWindowRegion 在 macOS 上没有系统级 Region 可设；点击穿透由
// darwinPointerLoop 按「鼠标位置 + 命中盒」轮询完成。这里负责把窗口改成真透明，
// 并确保穿透轮询已经启动。
func (a *App) updateWindowRegion(force bool) {
	// 单元测试（未启动 Wails）没有 ctx：原生调用依赖主线程 dispatch，测试协程里直接跳过。
	if a.ctx == nil {
		return
	}
	if force {
		a.applyDarwinTransparent()
	}
	a.ensureDarwinPointerLoop()
}

func (a *App) applyDarwinTransparent() {
	if C.dafeiyu_darwin_make_transparent() == 1 {
		if !darwinTransparentDone.Swap(true) {
			crashLog("darwin", "transparent ok "+platformWindowInfo())
		}
		return
	}
	// 80ms 轮询下"还没窗口"是常态，只在第一次记一条，避免日志刷屏。
	if !darwinNoWindowLogged.Swap(true) {
		crashLog("darwin", "transparent: waiting for pet window")
	}
}

func (a *App) ensureDarwinPointerLoop() {
	if darwinPointerLoopStarted.CompareAndSwap(false, true) {
		go a.darwinPointerLoop()
	}
}

// darwinShowWindowNoActivate 用 orderFront 显示（不 activate，不抢前台焦点）。
func darwinShowWindowNoActivate() bool {
	return C.dafeiyu_darwin_window_set_visible(1) == 1
}

func darwinHideWindowNative() bool {
	return C.dafeiyu_darwin_window_set_visible(0) == 1
}

// platformWindowInfo 返回主窗口的 NSWindow 属性（调试用）：transparent/尺寸/层级等。
func platformWindowInfo() string {
	buf := make([]byte, 512)
	n := C.dafeiyu_darwin_window_info((*C.char)(unsafe.Pointer(&buf[0])), C.int(len(buf)))
	if n <= 0 {
		return ""
	}
	return string(buf[:n])
}

// darwinPointerLoop 周期性判断鼠标是否落在可交互区域（角色命中区、气泡、面板），
// 据此开关窗口的 ignoresMouseEvents 实现逐像素点击穿透；同时把鼠标位置发成 cursor 事件，
// 驱动前端倾身 / 看向鼠标 / 悬停唤醒（与 Windows cursorLoop 对齐）。
func (a *App) darwinPointerLoop() {
	var lastIgnore = -1 // 只在状态变化时真正调用（跨线程 dispatch 有成本）
	const sentinel = -1 << 30
	lastX, lastY := float64(sentinel), float64(sentinel)
	lastOver := false
	setIgnore := func(v int) {
		if v == lastIgnore {
			return
		}
		lastIgnore = v
		C.dafeiyu_darwin_set_ignore_mouse(C.int(v))
	}
	for {
		time.Sleep(darwinPointerInterval)
		// 窗口可能比本协程晚创建：透明化成功前持续重试。
		if !darwinTransparentDone.Load() {
			a.applyDarwinTransparent()
		}

		a.mu.Lock()
		hidden := a.hidden
		fsHidden := a.fsHidden
		panel := a.panelOpen
		dragging := a.dragging
		init := a.petInit
		hit := a.hitBox
		px, py, ps := a.petX, a.petY, a.petScale
		boxes := append([]RegionBox(nil), a.regionBoxes...)
		hold := time.Now().Before(a.panelHold) || time.Now().Before(a.regionHold)
		a.mu.Unlock()

		if hidden || fsHidden {
			// 窗口不可见时不用管；恢复显示后状态会重新判定。
			lastIgnore = -1
			lastX, lastY = float64(sentinel), float64(sentinel)
			lastOver = false
			continue
		}

		var mx, my C.double
		if C.dafeiyu_darwin_cursor_pos(&mx, &my) == 0 {
			continue
		}
		x, y := float64(mx), float64(my)
		over := cursorOver(hit, boxes, px, py, ps, init, x, y)
		if x != lastX || y != lastY || over != lastOver {
			lastX, lastY, lastOver = x, y, over
			a.emit("cursor", map[string]interface{}{"x": x, "y": y, "over": over})
		}
		a.mu.Lock()
		a.interact = over || panel || dragging
		a.mu.Unlock()

		// 面板 / 拖拽 / 动作突变保持期：整窗可交互，避免面板被穿透点不到。
		if panel || dragging || hold || !init || len(boxes) == 0 {
			setIgnore(0)
			continue
		}
		if over {
			setIgnore(0)
		} else {
			setIgnore(1)
		}
	}
}

// 供 platform_other.go 中通用逻辑引用的 Linux 侧符号（darwin 构建给空实现）。
func probeLinuxFullscreen() fullscreenProbe   { return fullscreenProbe{} }
func (a *App) linuxSuppressFullscreenLocked() {}

// applyInteractive 在 macOS 上没有额外的整窗交互开关（穿透由 ignoresMouseEvents 轮询控制；
// 面板/拖拽期间 pointerLoop 直接整窗可交互）。
func (a *App) applyInteractive() {}

// applyFocusable：设置面板打开时激活应用并让宠物窗口成为 key window，关闭后撤销 key 状态
// （对应 Windows 的 WS_EX_NOACTIVATE 切换）。
func (a *App) applyFocusable(on bool) {
	if a.ctx == nil {
		return
	}
	v := C.int(0)
	if on {
		v = C.int(1)
	}
	C.dafeiyu_darwin_set_focusable(v)
}

// selfHealWindow 周期性兜底：恢复置顶层级/跨空间行为/透明属性，窗口意外消失时重新 orderFront。
func (a *App) selfHealWindow() bool {
	a.mu.Lock()
	ok := a.shown && !a.hidden && !a.fsHidden && !a.quitting
	a.mu.Unlock()
	if !ok {
		return false
	}
	if C.dafeiyu_darwin_heal_window(1) == 0 {
		return false
	}
	crashLog("self-heal", "darwin window attrs/visibility restored")
	a.applyDarwinTransparent()
	return true
}

// 调试桥：移动/点击真实光标（全局物理坐标，左上角原点）。
func setCursorPhysical(x, y int) {
	C.dafeiyu_darwin_warp_cursor(C.double(x), C.double(y))
}

func mouseClick(button string) {
	cs := C.CString(button)
	defer C.free(unsafe.Pointer(cs))
	C.dafeiyu_darwin_mouse_click(cs)
}
