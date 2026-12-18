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
// 据此开关窗口的 ignoresMouseEvents 实现逐像素点击穿透。
func (a *App) darwinPointerLoop() {
	var lastIgnore = -1 // 只在状态变化时真正调用（跨线程 dispatch 有成本）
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
		boxes := append([]RegionBox(nil), a.regionBoxes...)
		hold := time.Now().Before(a.panelHold) || time.Now().Before(a.regionHold)
		a.mu.Unlock()

		if hidden || fsHidden {
			// 窗口不可见时不用管；恢复显示后状态会重新判定。
			lastIgnore = -1
			continue
		}
		// 面板 / 拖拽 / 动作突变保持期：整窗可交互，避免面板被穿透点不到。
		if panel || dragging || hold || !init || len(boxes) == 0 {
			setIgnore(0)
			continue
		}
		var mx, my C.double
		if C.dafeiyu_darwin_mouse_in_window(&mx, &my) == 0 {
			// 鼠标不在窗口内：直接穿透到下层桌面。
			setIgnore(1)
			continue
		}
		x, y := float64(mx), float64(my)
		hit := false
		for _, b := range boxes {
			if x >= b.X && x <= b.X+b.W && y >= b.Y && y <= b.Y+b.H {
				hit = true
				break
			}
		}
		if hit {
			setIgnore(0)
		} else {
			setIgnore(1)
		}
	}
}

// 供 platform_other.go 中通用逻辑引用的 Linux 侧符号（darwin 构建给空实现）。
func probeLinuxFullscreen() fullscreenProbe   { return fullscreenProbe{} }
func (a *App) linuxSuppressFullscreenLocked() {}

// applyInteractive / applyFocusable 在 macOS 上暂无对应实现（窗口焦点行为由
// ignoresMouseEvents 轮询控制，设置面板输入依赖 Wails 默认窗口行为）。
func (a *App) applyInteractive()      {}
func (a *App) applyFocusable(on bool) {}
