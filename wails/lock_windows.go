//go:build windows

package main

import (
	"errors"
	"fmt"
	"runtime"
	"syscall"

	"golang.org/x/sys/windows"
)

// lockNamed 用命名互斥把跨进程的读-改-写串起来。
//
// 关键：Windows 互斥的归属是「系统线程」，而 Go 协程可能在 Wait 与 Release 之间
// 被调度到另一个线程，导致 ReleaseMutex 失败、锁永久不释放。因此加锁期间必须
// 用 LockOSThread 把协程钉在同一线程；同时最多等 3 秒，避免个别进程卡死时无限等待。
func lockNamed(name string) func() {
	runtime.LockOSThread()
	n, _ := syscall.UTF16PtrFromString(name)
	h, err := windows.CreateMutex(nil, false, n)
	if err != nil && !errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		runtime.UnlockOSThread()
		return func() {}
	}
	if h == 0 {
		runtime.UnlockOSThread()
		return func() {}
	}
	r, _ := windows.WaitForSingleObject(h, 3000)
	if r != windows.WAIT_OBJECT_0 && r != uint32(windows.WAIT_ABANDONED) {
		windows.CloseHandle(h)
		runtime.UnlockOSThread()
		crashLog("lock", fmt.Sprintf("acquire failed (%d) %s", r, name))
		return func() {}
	}
	return func() {
		_ = windows.ReleaseMutex(h)
		windows.CloseHandle(h)
		runtime.UnlockOSThread()
	}
}
