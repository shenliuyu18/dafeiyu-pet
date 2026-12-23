//go:build linux && !windows

package main

// Linux 鼠标跟踪：用 XQueryPointer 读全局光标位置，换算成窗口内 CSS 坐标后发
// cursor 事件，驱动前端倾身 / 看向鼠标 / 悬停唤醒（与 Windows cursorLoop 对齐）。
// 点击穿透本身由 X11 ShapeInput 控制（region_linux.go）；XWayland 下 XQueryPointer
// 仍能读到指针位置，Wayland 原生会话不可用时该功能自动退化为不触发。

/*
#cgo pkg-config: x11
#include <X11/Xlib.h>
#include <stdlib.h>

static int dafeiyu_x11_pointer(Display *d, int *rx, int *ry) {
    Window root = DefaultRootWindow(d);
    Window rr, cr;
    int winx = 0, winy = 0;
    unsigned int mask = 0;
    return XQueryPointer(d, root, &rr, &cr, rx, ry, &winx, &winy, &mask);
}
*/
import "C"

import (
	"sync"
	"time"
)

var cursorEventsOnce sync.Once

func (a *App) startCursorEvents() {
	cursorEventsOnce.Do(func() {
		go a.linuxCursorLoop()
	})
}

func (a *App) linuxCursorLoop() {
	dpy := C.XOpenDisplay(nil)
	if dpy == nil {
		crashLog("cursor", "XOpenDisplay failed; cursor events disabled")
		return
	}
	defer C.XCloseDisplay(dpy)

	const sentinel = -1 << 30
	lastX, lastY := float64(sentinel), float64(sentinel)
	lastOver := false
	for {
		var rx, ry C.int
		if C.dafeiyu_x11_pointer(dpy, &rx, &ry) != 0 {
			a.mu.Lock()
			quitting, hidden, fsHidden, panel, dragging, init := a.quitting, a.hidden, a.fsHidden, a.panelOpen, a.dragging, a.petInit
			hit := a.hitBox
			px, py, ps := a.petX, a.petY, a.petScale
			wa := a.workArea
			scale := a.dpi
			boxes := append([]RegionBox(nil), a.regionBoxes...)
			a.mu.Unlock()
			if quitting {
				return
			}
			if scale <= 0 {
				scale = 1
			}
			// XQueryPointer 返回物理根坐标；workArea 是 GTK 逻辑坐标，先除以缩放再相减。
			cx := float64(rx)/scale - float64(wa.Left)
			cy := float64(ry)/scale - float64(wa.Top)
			over := cursorOver(hit, boxes, px, py, ps, init, cx, cy)
			moved := cx != lastX || cy != lastY
			if !hidden && !fsHidden && (moved || over != lastOver) {
				lastX, lastY, lastOver = cx, cy, over
				a.emit("cursor", map[string]interface{}{"x": cx, "y": cy, "over": over})
			}
			if hidden || fsHidden {
				lastX, lastY = float64(sentinel), float64(sentinel)
				lastOver = false
			}
			a.mu.Lock()
			a.interact = over || panel || dragging
			a.mu.Unlock()
			// 与 Windows 相同的动态采样频率：交互/靠近角色时 16ms，移动中 100ms，静止 250ms。
			sleep := 100 * time.Millisecond
			near := false
			if init && hit.W > 0 && hit.H > 0 {
				near = cx >= hit.X-90 && cx <= hit.X+hit.W+90 && cy >= hit.Y-90 && cy <= hit.Y+hit.H+90
			}
			if dragging || panel || over || near {
				sleep = 16 * time.Millisecond
			} else if !moved {
				sleep = 250 * time.Millisecond
			}
			time.Sleep(sleep)
			continue
		}
		time.Sleep(200 * time.Millisecond)
	}
}
