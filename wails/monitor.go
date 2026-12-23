//go:build windows

package main

import (
	"fmt"
	"sort"
	"strings"
	"sync"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// 多屏选择：把桌宠限制在某一块显示器上。
//
// 默认屏（""）沿用旧行为：窗口铺满主屏工作区，宠物坐标相对窗口左上角。
// 选定某块屏后，窗口仍铺满该屏工作区，只是工作区换成了那一块；
// 因此移动显示器 = 换 workArea + 把宠物坐标夹回新工作区，Region 换算不受影响。

const (
	monitorDefaultToPrimary = 0x00000001
	monitorinfofPrimary     = 0x00000001
)

type monitorEnumEntry struct {
	Key string `json:"key"`
	// LegacyKey 是旧版本的 m<left>_<top> 标识，仅用于兼容已保存的旧设置。
	LegacyKey string `json:"-"`
	Device    string `json:"-"`
	Label     string `json:"label"`
	X         int32  `json:"x"`
	Y         int32  `json:"y"`
	W         int32  `json:"w"`
	H         int32  `json:"h"`
	Work      RECT   `json:"work"`
	DPI       int    `json:"dpi"`
	Main      bool   `json:"main"`
}

var procEnumDisplayMonitors = user32.NewProc("EnumDisplayMonitors")
var shcore = windows.NewLazySystemDLL("shcore.dll")

var procGetDpiForMonitor = shcore.NewProc("GetDpiForMonitor")

// MONITORINFOEXW：带设备名，用于在镜像/同坐标场景下生成唯一 key。
type monitorInfoExW struct {
	CbSize    uint32
	RcMonitor RECT
	RcWork    RECT
	DwFlags   uint32
	SzDevice  [32]uint16
}

// deviceMoniker 把 \\.\DISPLAY39 之类设备名变成稳定的选项值。
func deviceMoniker(device string) string {
	d := strings.TrimPrefix(device, `\\.\`)
	d = strings.ReplaceAll(d, `\`, "_")
	d = strings.ReplaceAll(d, " ", "_")
	if d == "" {
		return ""
	}
	return "d" + d
}

func monikerOf(mi monitorInfo, idx int) string {
	if mi.DwFlags&monitorinfofPrimary != 0 {
		return "primary"
	}
	// 用工作区左上角做稳定标识：同一块屏在多次运行间不变，插拔顺序变化也不影响已保存的选择
	return "m" + itoa(int(mi.RcWork.Left)) + "_" + itoa(int(mi.RcWork.Top))
}

func labelOf(mi monitorInfo, idx int) string {
	return itoa(int(mi.RcWork.Right-mi.RcWork.Left)) + "×" + itoa(int(mi.RcWork.Bottom-mi.RcWork.Top))
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [12]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

// monitorEnumState 保存 EnumDisplayMonitors 回调的输出。
// syscall.NewCallback 的回调槽位进程内固定且不可释放，而 cursorLoop 每 2 秒都会
// 枚举一次显示器；回调必须只创建一次，否则长时间运行会耗尽槽位导致崩溃。
var (
	enumMonitorMu     sync.Mutex
	enumMonitorOut    []monitorEnumEntry
	enumMonitorActive bool
)

var enumMonitorCb = syscall.NewCallback(func(hMon uintptr, hdc uintptr, rect uintptr, data uintptr) uintptr {
	if !enumMonitorActive {
		return 1
	}
	ex := monitorInfoExW{CbSize: uint32(unsafe.Sizeof(monitorInfoExW{}))}
	if ok, _, _ := procGetMonitorInfoW.Call(hMon, uintptr(unsafe.Pointer(&ex))); ok == 0 {
		return 1
	}
	mi := monitorInfo{CbSize: uint32(unsafe.Sizeof(monitorInfo{})), RcMonitor: ex.RcMonitor, RcWork: ex.RcWork, DwFlags: ex.DwFlags}
	device := syscall.UTF16ToString(ex.SzDevice[:])
	key := deviceMoniker(device)
	if mi.DwFlags&monitorinfofPrimary != 0 {
		key = "primary"
	}
	dpi := 96
	if procGetDpiForMonitor.Find() == nil {
		var dx, dy uint32
		const mdtEffectiveDPI = 0
		if hr, _, _ := procGetDpiForMonitor.Call(hMon, mdtEffectiveDPI, uintptr(unsafe.Pointer(&dx)), uintptr(unsafe.Pointer(&dy))); hr == 0 && dx > 0 {
			dpi = int(dx)
		}
	}
	idx := len(enumMonitorOut)
	enumMonitorOut = append(enumMonitorOut, monitorEnumEntry{
		Key:       key,
		LegacyKey: monikerOf(mi, idx),
		Device:    device,
		Label:     labelOf(mi, idx),
		X:         mi.RcMonitor.Left,
		Y:         mi.RcMonitor.Top,
		W:         mi.RcMonitor.Right - mi.RcMonitor.Left,
		H:         mi.RcMonitor.Bottom - mi.RcMonitor.Top,
		Work:      mi.RcWork,
		DPI:       dpi,
		Main:      mi.DwFlags&monitorinfofPrimary != 0,
	})
	return 1
})

// listMonitors 枚举所有显示器（含工作区与 DPI），供设置页渲染下拉。
func listMonitors() []monitorEnumEntry {
	enumMonitorMu.Lock()
	defer enumMonitorMu.Unlock()
	enumMonitorOut = enumMonitorOut[:0]
	enumMonitorActive = true
	procEnumDisplayMonitors.Call(0, 0, enumMonitorCb, 0)
	enumMonitorActive = false
	out := append([]monitorEnumEntry(nil), enumMonitorOut...)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Main != out[j].Main {
			return out[i].Main
		}
		if out[i].X != out[j].X {
			return out[i].X < out[j].X
		}
		return out[i].Y < out[j].Y
	})
	return out
}

// monitorByKey 按保存的标识找显示器；找不到（拔掉了）返回 nil。
func monitorByKey(key string) *monitorEnumEntry {
	if key == "" {
		return nil
	}
	for _, m := range monitorEntries() {
		if m.Key == key || m.LegacyKey == key {
			mm := m
			return &mm
		}
	}
	return nil
}

// monitorEntries 返回枚举结果；枚举失败时用主屏工作区兜底，保证设置页始终有一项可选。
func monitorEntries() []monitorEnumEntry {
	mons := listMonitors()
	if len(mons) > 0 {
		return mons
	}
	wa := getWorkArea()
	w := wa.Right - wa.Left
	h := wa.Bottom - wa.Top
	return []monitorEnumEntry{{
		Key: "primary", Label: fmt.Sprintf("%d×%d", w, h),
		X: wa.Left, Y: wa.Top, W: w, H: h, Work: wa, DPI: 96, Main: true,
	}}
}

// validatedMonitorKey 返回仍然存在的选中屏标识；显示器被拔掉后返回 ""（跟随主屏）。
func (a *App) validatedMonitorKey() string {
	sel := a.getString("monitor", "")
	if sel == "" {
		return ""
	}
	for _, m := range monitorEntries() {
		if m.Key == sel {
			return sel
		}
		if m.LegacyKey == sel {
			// 旧版本保存的是 m<left>_<top>，升级后归一化为设备名 key。
			return m.Key
		}
	}
	return ""
}

// monitorListForUI 返回设置页需要的显示器列表；首个平铺项表示“跟随主屏”。
func (a *App) monitorListForUI() []map[string]interface{} {
	out := make([]map[string]interface{}, 0, maxInstances)
	sel := a.validatedMonitorKey()
	for i, m := range monitorEntries() {
		label := m.Label
		if i == 0 {
			label = "主屏 · " + label
		}
		out = append(out, map[string]interface{}{
			"key": m.Key, "label": label, "main": m.Main,
			"current": m.Key == sel || (sel == "" && m.Main),
		})
	}
	return out
}

// MonitorList 给前端读取显示器列表（设置页打开时调用）。
func (a *App) MonitorList() map[string]interface{} {
	return map[string]interface{}{"monitors": a.monitorListForUI(), "selected": a.validatedMonitorKey()}
}

// SetMonitor 切换宠物所在显示器：写入状态、移动窗口、夹取宠物位置。
func (a *App) SetMonitor(key string) map[string]interface{} {
	mons := monitorEntries()
	var target *monitorEnumEntry
	for i := range mons {
		if mons[i].Key == key || mons[i].LegacyKey == key || (key == "" && mons[i].Main) {
			target = &mons[i]
			break
		}
	}
	if target == nil {
		return map[string]interface{}{"ok": false, "error": t3("找不到这块显示器，可能已断开", "That monitor is not connected", "そのモニターは接続されていません")}
	}
	saved := ""
	if !target.Main {
		saved = target.Key // 保存规范 key（设备名），旧 key 自动升级
	}
	a.set("monitor", saved)
	a.saveState()
	a.moveToMonitor(target.Work, target.DPI)
	return map[string]interface{}{"ok": true, "monitor": saved}
}

// selectedWorkArea 返回当前应使用的工作区：选中屏有效则用它的工作区，否则主屏工作区。
func (a *App) selectedWorkArea() RECT {
	if key := a.getString("monitor", ""); key != "" {
		if m := monitorByKey(key); m != nil && m.Work.Right > m.Work.Left {
			return m.Work
		}
	}
	return getWorkArea()
}

// selectedMonitorDPI 返回选中屏的 DPI；拿不到时退回窗口当前 DPI。
// 窗口跨缩放屏后 GetDpiForWindow 可能滞后，直接读目标屏 DPI 可避免拿到旧值。
func (a *App) selectedMonitorDPI(h uintptr) float64 {
	mons := monitorEntries()
	if key := a.getString("monitor", ""); key != "" {
		for _, m := range mons {
			if (m.Key == key || m.LegacyKey == key) && m.DPI > 0 {
				return float64(m.DPI) / 96.0
			}
		}
	}
	for _, m := range mons {
		if m.Main && m.DPI > 0 {
			return float64(m.DPI) / 96.0
		}
	}
	if dpi := getDPI(h); dpi > 0 {
		return float64(dpi) / 96.0
	}
	return 1
}

// clampPetToWorkAreaLocked 按给定 DPI 缩放把宠物坐标夹回工作区。
func (a *App) clampPetToWorkAreaLocked(wa RECT, scale float64) {
	if scale <= 0 {
		scale = 1
	}
	ww := float64(wa.Right-wa.Left) / scale
	wh := float64(wa.Bottom-wa.Top) / scale
	ps := a.petScale
	if a.petX > ww-80*ps {
		a.petX = ww - 80*ps
	}
	if a.petY > wh-80*ps {
		a.petY = wh - 80*ps
	}
	if a.petX < 0 {
		a.petX = 0
	}
	if a.petY < 0 {
		a.petY = 0
	}
}

// moveToMonitor 把窗口铺到目标工作区，并把宠物坐标夹进新工作区。
// targetDPI 来自目标显示器的 GetDpiForMonitor；窗口还没搬过去时 getDPI(h) 拿到的
// 仍是原屏 DPI，所以优先用 targetDPI，避免首帧按旧 DPI 夹取。
func (a *App) moveToMonitor(wa RECT, targetDPI int) {
	a.windowOpMu.Lock()
	defer a.windowOpMu.Unlock()
	a.mu.Lock()
	h := a.hwnd
	a.workArea = wa
	a.mu.Unlock()

	scale := 1.0
	if targetDPI > 0 {
		scale = float64(targetDPI) / 96.0
	} else if dpi := getDPI(h); dpi > 0 {
		scale = float64(dpi) / 96.0
	}
	a.mu.Lock()
	a.dpi = scale
	a.clampPetToWorkAreaLocked(wa, scale)
	px, py := a.petX, a.petY
	a.mu.Unlock()

	if h != 0 {
		procSetWindowPos.Call(h, hwndTopmost, uintptr(wa.Left), uintptr(wa.Top),
			uintptr(wa.Right-wa.Left), uintptr(wa.Bottom-wa.Top), swpNoActivate)
	}
	crashLog("monitor", "moved to work area")
	a.updateWindowRegion(true)
	// 前端按窗口内坐标渲染，通知它刷新画布尺寸与位置
	a.emit("monitor-changed", map[string]interface{}{
		"x": px, "y": py,
		"w": wa.Right - wa.Left, "h": wa.Bottom - wa.Top,
	})
}
