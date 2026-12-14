//go:build !windows

package main

// 非 Windows 平台实现（macOS / Linux）。
// Windows 的窗口/托盘/多开/电源/自启/全屏/WebView2 内存在 win32.go、instance.go、
// tray_windows.go、power.go、autostart.go、fullscreen_windows.go、webview_mem_windows.go。
// 这里先提供可编译、可运行的最小实现：单实例、Wails 原生透明窗口、外部程序打开文件/链接，
// 其余系统集成后续按平台逐步替换为真实实现（见 docs/1.6.0-跨平台方案.md）。

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"strconv"
	"strings"
	"syscall"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// ---------------- 共享类型 ----------------

type RECT struct {
	Left, Top, Right, Bottom int32
}

type POINT struct {
	X, Y int32
}

// CSS 像素可见区域；与 win32.go 的 RegionBox 字段保持一致（前端会 JSON 解析）。
type RegionBox struct {
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
	W    float64 `json:"w"`
	H    float64 `json:"h"`
	Hit  bool    `json:"hit"`
	Soft bool    `json:"soft,omitempty"`
}

type Tray struct {
	hwnd uintptr
}

type trayBroadcastQueue struct {
	q chan string
}

// ---------------- 多开常量与变量 ----------------

const (
	maxInstances  = 16
	warnInstances = 4
)

var (
	instanceSlot      = 1
	instanceIsLeader  = true
	useLocalNamespace bool
)

func baseInstanceName() string {
	name := "dafeiyu-desktop-pet-wails"
	if isLite() {
		name += "-lite"
	}
	return name
}

func slotMutexName(slot int) string { return fmt.Sprintf("%s-%d", baseInstanceName(), slot) }

func configRootDir() string {
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		dir = os.Getenv("HOME")
	}
	return filepath.Join(dir, appDataDirName())
}

func instancesDir() string { return filepath.Join(configRootDir(), "instances") }

func itoa(n int) string { return strconv.Itoa(n) }

func argValue(name string) string {
	for i := 1; i < len(os.Args); i++ {
		a := os.Args[i]
		if a == name && i+1 < len(os.Args) {
			return os.Args[i+1]
		}
		if strings.HasPrefix(a, name+"=") {
			return strings.TrimPrefix(a, name+"=")
		}
	}
	return ""
}

func instanceCount() int { return 1 }

func leaderSlot() int { return 1 }

func acquireInstanceSlot(preferred int) bool {
	if preferred >= 1 && preferred <= maxInstances {
		instanceSlot = preferred
	}
	instanceIsLeader = true
	return true
}

func activateLeader() {}

func shouldReportSlotLimit(preferred int) bool { return false }

func infoBox(text string) { crashLog("info", text) }

func confirmBox(text string) bool { return false }

func newToken() string { return "local" }

func startInstanceIPC(a *App) {}

func broadcast(cmd string) {}

func callInstance(slot int, cmd string, body []byte) ([]byte, error) {
	return nil, fmt.Errorf("multi-instance is not supported on this platform yet")
}

func removeEndpoint(slot int) {}

func addRestoreSlot() {}

func removeRestoreSlot() {}

func snapshotRestoreForRestart() {}

func clearRestartSnapshot() {}

func runRestoreSession() {}

func runResumeRestartHelper() {}

func instanceLaunchArgs(extra ...string) []string { return append([]string{}, extra...) }

func (a *App) instanceLoop() {}

func (a *App) InstanceInfo() map[string]interface{} {
	return map[string]interface{}{
		"slot":   instanceSlot,
		"leader": instanceIsLeader,
		"count":  1,
		"max":    maxInstances,
	}
}

// ---------------- 窗口 ----------------

func (a *App) hideWindow() {
	a.mu.Lock()
	a.hidden = true
	a.mu.Unlock()
	if a.ctx != nil {
		runtime.WindowHide(a.ctx)
	}
}

func (a *App) windowVisible() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return !a.hidden
}

func (a *App) showPetWindow(forced bool) {
	a.mu.Lock()
	a.hidden = false
	a.mu.Unlock()
	if a.ctx != nil {
		runtime.WindowShow(a.ctx)
	}
}

func (a *App) showInactive() { a.showPetWindow(true) }

func (a *App) applyInteractive() {}

func (a *App) applyFocusable(on bool) {}

func (a *App) updateWindowRegion(force bool) {}

func (a *App) SetupWindow() {}

func (a *App) cursorLoop() {}

func (a *App) maybeTrimWebviewMemory() {}

func trimWebviewWorkingSets() (int64, int64) { return 0, 0 }

func windowsBuildNumber() uint32 { return 0 }

// ---------------- 凭据与外部程序 ----------------

func dpapiProtect(data []byte) ([]byte, error)   { return data, nil }
func dpapiUnprotect(data []byte) ([]byte, error) { return data, nil }

// openExternal 用系统默认程序打开文件或 URL：macOS 用 open，其余 Unix 用 xdg-open。
func openExternal(target string) error {
	if goruntime.GOOS == "darwin" {
		return exec.Command("open", target).Start()
	}
	return exec.Command("xdg-open", target).Start()
}

func shellOpenPath(path string) error { return openExternal(path) }

func openURL(ctx context.Context, url string) error { return openExternal(url) }

func runtimeEventsEmit(ctx context.Context, name string, payload interface{}) {
	runtime.EventsEmit(ctx, name, payload)
}

func quitApp(ctx context.Context) { runtime.Quit(ctx) }

func hiddenProcAttr() *syscall.SysProcAttr { return &syscall.SysProcAttr{} }

func openFileDialog(ctx context.Context, title, appLabel, allLabel string) (string, error) {
	return runtime.OpenFileDialog(ctx, runtime.OpenDialogOptions{
		Title: title,
		Filters: []runtime.FileFilter{
			{DisplayName: appLabel, Pattern: "*"},
			{DisplayName: allLabel, Pattern: "*.*"},
		},
	})
}

func pickPackFile(ctx context.Context, title, packLabel, allLabel string) (string, error) {
	return runtime.OpenFileDialog(ctx, runtime.OpenDialogOptions{
		Title: title,
		Filters: []runtime.FileFilter{
			{DisplayName: packLabel, Pattern: "*.zip"},
			{DisplayName: allLabel, Pattern: "*.*"},
		},
	})
}

// 调试桥使用：非 Windows 没有窗口消息，保留同名出口避免调试代码分叉。
const wmTrayMenu = 0

type dummyProc struct{}

func (dummyProc) Call(args ...uintptr) (uintptr, uintptr, error) { return 0, 0, nil }

var procPostMessage = dummyProc{}

const (
	accentEnableBlurBehind = 2
	accentDisabled         = 0
)

func applyAccentPolicy(h uintptr, state, flags, gradient uint32) bool { return false }

func setCursorPhysical(x, y int) {}

func mouseClick(button string) {}

func (a *App) DebugState() map[string]interface{} {
	a.mu.Lock()
	defer a.mu.Unlock()
	return map[string]interface{}{
		"platform":    "unix",
		"slot":        instanceSlot,
		"visible":     !a.hidden,
		"regionBoxes": a.regionBoxes,
		"hitBox":      a.hitBox,
	}
}

// ---------------- 托盘 / 通知 ----------------

func (a *App) trayRefresh() {}

func (a *App) stopTray() {}

func (a *App) closeTrayBroadcast() {}

func (a *App) balloon(kind, title, content string) {
	crashLog("balloon-"+kind, title+": "+content)
}

func (a *App) startTray() {}

func (a *App) ensureTray() {}

func (a *App) toggleVisible() {
	if a.windowVisible() {
		a.hideWindow()
	} else {
		a.showPetWindow(true)
	}
}

// ---------------- 全屏避让（先不做） ----------------

func (a *App) fullscreenLoop() {}

func (a *App) FullscreenDiagnostics() map[string]interface{} {
	return map[string]interface{}{
		"enabled": false, "active": false, "signal": "unsupported",
		"hidden": false, "fsHidden": false,
		"hits": 0, "clears": 0, "confirmTicks": 0, "clearTicks": 0,
		"restoreDelayMs": 0, "rehideDelayMs": 0,
		"entries": []interface{}{},
	}
}

func (a *App) selfHealWindow() bool { return false }

func (a *App) ReportVisualStall(kind, detail string) { crashLog("visual-"+kind, detail) }

// ---------------- 电源 ----------------

func normalizePowerSave(v string) string {
	switch v {
	case "on", "off":
		return v
	default:
		return "auto"
	}
}

func powerSavingActive(mode string, onAC, known bool) bool {
	switch normalizePowerSave(mode) {
	case "on":
		return true
	case "off":
		return false
	default:
		return known && !onAC
	}
}

func (a *App) PowerStatus() map[string]interface{} {
	a.mu.Lock()
	mode := "auto"
	onAC, known := true, false
	if a.state != nil {
		mode = normalizePowerSave(strv(a.state["powerSave"], "auto"))
	}
	onAC, known = a.powerOnAC, a.powerKnown
	a.mu.Unlock()
	return map[string]interface{}{
		"mode":   mode,
		"onAC":   onAC,
		"known":  known,
		"saving": powerSavingActive(mode, onAC, known),
	}
}

func (a *App) startPowerStatusLoop() {}

func startPowerMonitor(a *App) {}

func (a *App) scheduleResumeCheck() {}

func (a *App) resumeHealthCheck() {}

func (a *App) restartAfterResume(reason string) {}

func (a *App) PowerAck(seq int) {}

// ---------------- 开机自启（先禁用） ----------------

func (a *App) AutostartStatus() map[string]interface{} {
	return map[string]interface{}{"enabled": false, "task": false, "supported": false}
}

func (a *App) applyLoginItem() {}

func (a *App) applyLoginItemAsync() {}

func (a *App) setAutostartTask(on bool) error {
	return fmt.Errorf("autostart is not supported on this platform yet")
}

func (a *App) autostartTaskExists() bool { return false }

func (a *App) cleanLegacyRunEntries() {}

// ---------------- 显示器 ----------------

func (a *App) MonitorList() map[string]interface{} {
	return map[string]interface{}{"monitors": []interface{}{}, "selected": ""}
}

func (a *App) SetMonitor(key string) map[string]interface{} {
	return map[string]interface{}{"ok": false, "error": "monitor selection is not supported on this platform yet"}
}
