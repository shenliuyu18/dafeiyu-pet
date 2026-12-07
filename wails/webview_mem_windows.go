package main

import (
	"os"
	"syscall"
	"time"
	"unsafe"
)

// WebView2 工作集回收
//
// 实测：闲置时对 WebView2 各子进程调用 EmptyWorkingSet，可把合计工作集从
// 约 400–600 MB 压到十几 MB；用到的页会在需要时自然换回，实测 rAF 无明显卡顿。
// 这是把内存成本往后推、而非真正释放，因此：
//   - 只在完全空闲（不拖拽 / 不开面板 / 不在全屏隐藏）时执行；
//   - 低频率（两次回收至少间隔 wsTrimMinInterval）；
//   - 工作集合计超过阈值才动手，避免无谓的反复换入换出。

const (
	processSetQuota               = 0x0100
	processQueryLimitedInfo       = 0x1000
	th32csSnapProcess             = 0x00000002
	wsTrimMinInterval             = 3 * time.Minute
	wsTrimThresholdBytes    int64 = 300 << 20 // 工作集合计超过 300MB 才回收
)

var (
	psapi                        = syscall.NewLazyDLL("psapi.dll")
	procEmptyWorkingSet          = psapi.NewProc("EmptyWorkingSet")
	procCreateToolhelp32Snapshot = kernel32.NewProc("CreateToolhelp32Snapshot")
	procProcess32FirstW          = kernel32.NewProc("Process32FirstW")
	procProcess32NextW           = kernel32.NewProc("Process32NextW")
	procGetProcessMemoryInfo     = psapi.NewProc("GetProcessMemoryInfo")
)

type processEntry32W struct {
	Size            uint32
	CntUsage        uint32
	ProcessID       uint32
	DefaultHeapID   uintptr
	ModuleID        uint32
	CntThreads      uint32
	ParentProcessID uint32
	PriClassBase    int32
	Flags           uint32
	ExeFile         [260]uint16
}

type processMemoryCounters struct {
	Cb                         uint32
	PageFaultCount             uint32
	PeakWorkingSetSize         uintptr
	WorkingSetSize             uintptr
	QuotaPeakPagedPoolUsage    uintptr
	QuotaPagedPoolUsage        uintptr
	QuotaPeakNonPagedPoolUsage uintptr
	QuotaNonPagedPoolUsage     uintptr
	PagefileUsage              uintptr
	PeakPagefileUsage          uintptr
}

func listChildPIDs(parent int32) []int32 {
	snap, _, _ := procCreateToolhelp32Snapshot.Call(th32csSnapProcess, 0)
	if snap == ^uintptr(0) || snap == 0 {
		return nil
	}
	defer procCloseHandle.Call(snap)
	var e processEntry32W
	e.Size = uint32(unsafe.Sizeof(e))
	var out []int32
	r, _, _ := procProcess32FirstW.Call(snap, uintptr(unsafe.Pointer(&e)))
	for r != 0 {
		if int32(e.ParentProcessID) == parent {
			out = append(out, int32(e.ProcessID))
		}
		e.Size = uint32(unsafe.Sizeof(e))
		r, _, _ = procProcess32NextW.Call(snap, uintptr(unsafe.Pointer(&e)))
	}
	return out
}

// collectWebviewTree 收集父进程下所有后代 PID。WebView2 的 browser 进程是本进程的直接子进程，
// 它的 gpu/renderer/utility 又是 browser 的子进程，需要递归展开。
func collectWebviewTree(root int32) []int32 {
	seen := map[int32]bool{}
	var walk func(pid int32)
	walk = func(pid int32) {
		for _, c := range listChildPIDs(pid) {
			if seen[c] {
				continue
			}
			seen[c] = true
			walk(c)
		}
	}
	walk(root)
	out := make([]int32, 0, len(seen))
	for p := range seen {
		out = append(out, p)
	}
	return out
}

func workingSetOf(h uintptr) int64 {
	var mc processMemoryCounters
	mc.Cb = uint32(unsafe.Sizeof(mc))
	if ok, _, _ := procGetProcessMemoryInfo.Call(h, uintptr(unsafe.Pointer(&mc)), uintptr(mc.Cb)); ok == 0 {
		return 0
	}
	return int64(mc.WorkingSetSize)
}

// trimWebviewWorkingSets 对当前进程的所有后代回收工作集，返回（回收前合计、回收后合计）。
func trimWebviewWorkingSets() (before, after int64) {
	tree := collectWebviewTree(int32(os.Getpid()))
	type entry struct {
		h    uintptr
		work int64
	}
	var entries []entry
	for _, pid := range tree {
		h, _, _ := procOpenProcess.Call(processSetQuota|processQueryLimitedInfo, 0, uintptr(pid))
		if h == 0 {
			continue
		}
		entries = append(entries, entry{h: h, work: workingSetOf(h)})
		before += entries[len(entries)-1].work
	}
	defer func() {
		for _, e := range entries {
			procCloseHandle.Call(e.h)
		}
	}()
	for _, e := range entries {
		procEmptyWorkingSet.Call(e.h)
		after += workingSetOf(e.h)
	}
	return before, after
}

// maybeTrimWebviewMemory 在完全空闲、距上次回收够久、且工作集确实偏大时回收一次。
func (a *App) maybeTrimWebviewMemory() {
	a.mu.Lock()
	if a.dragging || a.panelOpen || a.quitting || a.hidden || a.fsHidden {
		a.mu.Unlock()
		return
	}
	if time.Since(a.wsTrimAt) < wsTrimMinInterval {
		a.mu.Unlock()
		return
	}
	a.wsTrimAt = time.Now()
	a.mu.Unlock()

	// 先估算工作集，超过阈值才真正回收
	tree := collectWebviewTree(int32(os.Getpid()))
	var total int64
	for _, pid := range tree {
		h, _, _ := procOpenProcess.Call(processQueryLimitedInfo, 0, uintptr(pid))
		if h == 0 {
			continue
		}
		total += workingSetOf(h)
		procCloseHandle.Call(h)
	}
	if total < wsTrimThresholdBytes {
		return
	}
	before, after := trimWebviewWorkingSets()
	crashLog("memory", "webview ws trim "+itoa(int(before>>20))+"MB -> "+itoa(int(after>>20))+"MB")
}
