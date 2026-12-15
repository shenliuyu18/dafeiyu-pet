//go:build darwin && !windows

package main

// fyne/systray 的 macOS 后端（NSStatusItem）必须在主线程启动，
// 而 Wails 已占用主线程跑 AppKit 事件循环，所以通过 dispatch_async
// 把一个 Go 回调投递到主队列，再由它调用 systray 的 start。

/*
#include <dispatch/dispatch.h>
void dispatch_tray_start(void);
*/
import "C"

var trayStartFn func()

//export trayMainStart
func trayMainStart() {
	if trayStartFn != nil {
		trayStartFn()
	}
}

func trayStartOnMain(start func()) {
	trayStartFn = start
	C.dispatch_tray_start()
}
