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
	"regexp"
	goruntime "runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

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

// 单实例：非 Windows 用 flock 槽位锁（每槽一个 lock 文件），最多 16 只。
var instanceLocks = map[int]*os.File{}

func lockPath(slot int) string {
	return filepath.Join(configRootDir(), fmt.Sprintf("instance-%d.lock", slot))
}

func tryLockSlotFile(slot int) (*os.File, bool) {
	_ = os.MkdirAll(configRootDir(), 0o755)
	f, err := os.OpenFile(lockPath(slot), os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, false
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = f.Close()
		return nil, false
	}
	return f, true
}

func instanceCount() int {
	// 统计「已被其它进程占用」的槽位：拿不到锁即视为有人用；能拿到的是空闲槽。
	n := 0
	for s := 1; s <= maxInstances; s++ {
		if f, ok := tryLockSlotFile(s); ok {
			_ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
			_ = f.Close()
		} else {
			n++
		}
	}
	return n
}

func acquireInstanceSlot(preferred int) bool {
	if preferred >= 1 && preferred <= maxInstances {
		if f, ok := tryLockSlotFile(preferred); ok {
			instanceLocks[preferred] = f
			instanceSlot = preferred
			instanceIsLeader = leaderSlot() == preferred
			return true
		}
		return false
	}
	for s := 1; s <= maxInstances; s++ {
		if f, ok := tryLockSlotFile(s); ok {
			instanceLocks[s] = f
			instanceSlot = s
			instanceIsLeader = leaderSlot() == s
			return true
		}
	}
	return false
}

func shouldReportSlotLimit(preferred int) bool { return false }

func infoBox(text string) { crashLog("info", text) }

// 无原生确认框时默认放行，避免手动多开被无提示地挡住。
func confirmBox(text string) bool { return true }

func addRestoreSlot() {}

func removeRestoreSlot() {}

func snapshotRestoreForRestart() {}

func clearRestartSnapshot() {}

func runRestoreSession() {}

func runResumeRestartHelper() {}

func instanceLaunchArgs(extra ...string) []string { return append([]string{}, extra...) }

func (a *App) instanceLoop() {
	// 只有启动最早的实例负责托盘；它退出后由下一个（启动时间次早的）实例接管。
	for {
		if leaderSlot() == instanceSlot {
			a.ensureTray()
		}
		time.Sleep(2 * time.Second)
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
	a.shown = true
	a.mu.Unlock()
	if a.ctx != nil {
		runtime.WindowShow(a.ctx)
	}
	// 显示后立即按当前/兜底命中盒设置 X11 输入区域，避免透明区抢鼠标；
	// 稍后再刷一次，覆盖窗口映射完成后系统可能重置形状的情况。
	a.updateWindowRegion(true)
	// 窗口显示 / 尺寸变化后 WKWebView 的不透明背景可能被重置，透明化要再跑一次。
	time.AfterFunc(300*time.Millisecond, func() { a.updateWindowRegion(true) })
	time.AfterFunc(1200*time.Millisecond, func() { a.updateWindowRegion(true) })
}

func (a *App) showInactive() { a.showPetWindow(true) }

func (a *App) applyInteractive() {}

func (a *App) applyFocusable(on bool) {}

// SetupWindow 与 Windows 的 2.5s 兜底对齐：前端未及时报到首帧时也要把窗口显示出来。
// 另外非 Windows 没有 Windows 那样的"铺满工作区的整屏画布"初始化逻辑，窗口默认是
// 800×600；宠物坐标、气泡定位都按整块工作区换算，窗口不铺满就会错位（气泡跑到窗口
// 角落）。这里在显示前把窗口挪到主屏工作区并撑满，与 Windows 语义对齐。
func (a *App) SetupWindow() {
	a.fillWorkArea()
	go func() {
		time.Sleep(3 * time.Second)
		a.mu.Lock()
		shown := a.shown
		a.mu.Unlock()
		if !shown {
			a.showPetWindow(true)
		}
	}()
}

// fillWorkArea 把窗口铺满主屏。非 Windows 用 Wails 的屏幕信息接口拿尺寸，
// 失败时保持原尺寸，不影响启动。Wails 的 Screen 不带原点坐标，单屏场景直接用
// (0,0)；多屏由设置里的"显示器"下拉单独处理（moveToMonitor）。
func (a *App) fillWorkArea() {
	if a.ctx == nil {
		return
	}
	screens, err := runtime.ScreenGetAll(a.ctx)
	if err != nil || len(screens) == 0 {
		return
	}
	target := screens[0]
	for i := range screens {
		if screens[i].IsPrimary {
			target = screens[i]
			break
		}
	}
	w, h := target.Size.Width, target.Size.Height
	if w <= 0 || h <= 0 {
		w, h = target.Width, target.Height
	}
	if w <= 0 || h <= 0 {
		return
	}
	runtime.WindowSetPosition(a.ctx, 0, 0)
	runtime.WindowSetSize(a.ctx, w, h)
	a.mu.Lock()
	a.workArea = RECT{Left: 0, Top: 0, Right: int32(w), Bottom: int32(h)}
	a.mu.Unlock()
}

func (a *App) cursorLoop() {}

func (a *App) maybeTrimWebviewMemory() {}

func trimWebviewWorkingSets() (int64, int64) { return 0, 0 }

func windowsBuildNumber() uint32 { return 0 }

// ---------------- 凭据与外部程序 ----------------
// dpapiProtect / dpapiUnprotect 见 secret_other.go（钥匙串 + AES-GCM）。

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
	out := map[string]interface{}{
		"platform":    "unix",
		"slot":        instanceSlot,
		"visible":     !a.hidden,
		"regionBoxes": a.regionBoxes,
		"hitBox":      a.hitBox,
	}
	a.mu.Unlock()
	if info := platformWindowInfo(); info != "" {
		out["windowInfo"] = info
	}
	return out
}

// ---------------- 托盘 / 通知 ----------------

func (a *App) closeTrayBroadcast() {}

func (a *App) balloon(kind, title, content string) {
	crashLog("balloon-"+kind, title+": "+content)
	if goruntime.GOOS == "darwin" {
		script := fmt.Sprintf("display notification %q with title %q", content, title)
		_ = exec.Command("osascript", "-e", script).Start()
		return
	}
	_ = exec.Command("notify-send", title, content).Start()
}

func (a *App) toggleVisible() {
	if a.windowVisible() {
		a.hideWindow()
	} else {
		a.showPetWindow(true)
	}
}

// ---------------- 全屏避让（先不做） ----------------

// x11ActiveFullscreen 读取 EWMH 前台窗口是否处于全屏（Linux/X11）。
func x11ActiveFullscreen() bool {
	if goruntime.GOOS == "darwin" {
		return false
	}
	out, err := exec.Command("xprop", "-root", "_NET_ACTIVE_WINDOW").Output()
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
	st, err := exec.Command("xprop", "-id", id, "_NET_WM_STATE").Output()
	if err != nil {
		return false
	}
	return strings.Contains(string(st), "_NET_WM_STATE_FULLSCREEN")
}

func (a *App) restoreFromFullscreen() {
	a.mu.Lock()
	was := a.fsHidden
	a.fsHidden = false
	a.mu.Unlock()
	if was {
		a.showPetWindow(true)
	}
}

func (a *App) fullscreenLoop() {
	if goruntime.GOOS == "darwin" {
		return
	}
	t := time.NewTicker(time.Second)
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
		hidden := a.fsHidden
		busy := a.panelOpen || a.dragging
		a.mu.Unlock()
		if !enabled {
			if hidden {
				a.restoreFromFullscreen()
			}
			continue
		}
		if x11ActiveFullscreen() {
			if !hidden && !busy {
				a.mu.Lock()
				a.fsHidden = true
				a.mu.Unlock()
				a.hideWindow()
			}
		} else if hidden {
			a.restoreFromFullscreen()
		}
	}
}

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

// currentPowerStatus 读取电源状态：Linux 读 /sys/class/power_supply；macOS 暂无稳定接口。
func currentPowerStatus() (bool, bool) {
	if goruntime.GOOS == "darwin" {
		return true, false
	}
	base := "/sys/class/power_supply"
	entries, err := os.ReadDir(base)
	if err != nil {
		return true, false
	}
	hasBattery, acOnline := false, false
	for _, e := range entries {
		p := filepath.Join(base, e.Name())
		tb, _ := os.ReadFile(filepath.Join(p, "type"))
		switch strings.TrimSpace(string(tb)) {
		case "Mains", "AC", "ACAD":
			ob, _ := os.ReadFile(filepath.Join(p, "online"))
			if strings.TrimSpace(string(ob)) == "1" {
				acOnline = true
			}
		case "Battery":
			hasBattery = true
		}
	}
	if !hasBattery && !acOnline {
		return true, false
	}
	return acOnline, true
}

func (a *App) startPowerStatusLoop() {
	go func() {
		for {
			onAC, known := currentPowerStatus()
			a.mu.Lock()
			changed := a.powerOnAC != onAC || a.powerKnown != known
			a.powerOnAC, a.powerKnown = onAC, known
			mode := "auto"
			if a.state != nil {
				mode = normalizePowerSave(strv(a.state["powerSave"], "auto"))
			}
			a.mu.Unlock()
			if changed && a.ctx != nil {
				runtime.EventsEmit(a.ctx, "power-mode", map[string]interface{}{"onAC": onAC, "known": known, "mode": mode})
			}
			time.Sleep(30 * time.Second)
		}
	}()
}

func startPowerMonitor(a *App) {}

func (a *App) scheduleResumeCheck() {}

func (a *App) resumeHealthCheck() {}

func (a *App) restartAfterResume(reason string) {}

func (a *App) PowerAck(seq int) {}

// ---------------- 开机自启（Linux autostart.desktop / macOS LaunchAgent） ----------------

func autostartSuffix() string {
	if isLite() {
		return "-lite"
	}
	return ""
}

func linuxAutostartPath() string {
	base, _ := os.UserConfigDir()
	return filepath.Join(base, "autostart", "dafeiyu-pet"+autostartSuffix()+".desktop")
}

func macLaunchAgentPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Library", "LaunchAgents", "com.shenliuyu.dafeiyu"+autostartSuffix()+".plist")
}

func autostartPath() string {
	if goruntime.GOOS == "darwin" {
		return macLaunchAgentPath()
	}
	return linuxAutostartPath()
}

func (a *App) setAutostartTask(on bool) error {
	p := autostartPath()
	if !on {
		if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	var content string
	if goruntime.GOOS == "darwin" {
		content = fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
  <key>Label</key><string>com.shenliuyu.dafeiyu%s</string>
  <key>ProgramArguments</key><array><string>%s</string></array>
  <key>RunAtLoad</key><true/>
</dict></plist>
`, autostartSuffix(), exe)
	} else {
		content = fmt.Sprintf("[Desktop Entry]\nType=Application\nName=%s\nExec=\"%s\"\nX-GNOME-Autostart-enabled=true\nTerminal=false\n", appName(), exe)
	}
	return os.WriteFile(p, []byte(content), 0o644)
}

func (a *App) autostartTaskExists() bool {
	_, err := os.Stat(autostartPath())
	return err == nil
}

func (a *App) cleanLegacyRunEntries() {}

func (a *App) AutostartStatus() map[string]interface{} {
	return map[string]interface{}{"enabled": a.autostartTaskExists(), "task": true, "supported": true}
}

func (a *App) applyLoginItem() {
	a.mu.Lock()
	on := false
	if a.state != nil {
		on = boolv(a.state["autoStart"], false)
	}
	a.mu.Unlock()
	_ = a.setAutostartTask(on)
}

func (a *App) applyLoginItemAsync() { go a.applyLoginItem() }

// ---------------- 显示器 ----------------

type monitorGeom struct {
	key, label string
	x, y, w, h int
	main       bool
}

// linuxMonitorGeom 用 xrandr 解析各显示器几何；macOS 或无 xrandr 时返回空。
func linuxMonitorGeom() []monitorGeom {
	if goruntime.GOOS == "darwin" {
		return nil
	}
	out, err := exec.Command("xrandr", "--listmonitors").Output()
	if err != nil {
		return nil
	}
	// 形如： 0: +rdp-0 2560/677x1600/423+0+0  rdp-0
	re := regexp.MustCompile(`(?m)^\s*(\d+):\s+\+?([^\s]+)\s+(\d+)/\d+x(\d+)/\d+\+(\d+)\+(\d+)`)
	var list []monitorGeom
	for _, m := range re.FindAllStringSubmatch(string(out), -1) {
		w, _ := strconv.Atoi(m[3])
		h, _ := strconv.Atoi(m[4])
		x, _ := strconv.Atoi(m[5])
		y, _ := strconv.Atoi(m[6])
		list = append(list, monitorGeom{
			key: m[1], label: m[2], x: x, y: y, w: w, h: h,
			main: len(list) == 0,
		})
	}
	return list
}

func (a *App) MonitorList() map[string]interface{} {
	a.mu.Lock()
	selected := ""
	if a.state != nil {
		selected = strv(a.state["monitor"], "")
	}
	a.mu.Unlock()

	monitors := make([]map[string]interface{}, 0, 1)
	if geos := linuxMonitorGeom(); len(geos) > 0 {
		for _, g := range geos {
			cur := selected == g.key || (selected == "" && g.main)
			monitors = append(monitors, map[string]interface{}{
				"key": g.key, "label": fmt.Sprintf("%s (%dx%d)", g.label, g.w, g.h),
				"main": g.main, "current": cur,
			})
		}
	} else if a.ctx != nil {
		if screens, err := runtime.ScreenGetAll(a.ctx); err == nil {
			for i, s := range screens {
				key := strconv.Itoa(i)
				cur := selected == key || (selected == "" && (s.IsCurrent || s.IsPrimary))
				monitors = append(monitors, map[string]interface{}{
					"key": key, "label": fmt.Sprintf("Display %d", i+1), "main": s.IsPrimary, "current": cur,
				})
			}
		}
	}
	if selected == "" {
		for _, m := range monitors {
			if main, _ := m["main"].(bool); main {
				if k, ok := m["key"].(string); ok {
					selected = k
				}
				break
			}
		}
	}
	return map[string]interface{}{"monitors": monitors, "selected": selected}
}

func (a *App) SetMonitor(key string) map[string]interface{} {
	a.mu.Lock()
	if a.state != nil {
		a.state["monitor"] = key
	}
	a.mu.Unlock()
	a.saveState()
	if a.ctx == nil {
		return map[string]interface{}{"ok": false, "error": "no context"}
	}
	if geos := linuxMonitorGeom(); len(geos) > 0 {
		i, err := strconv.Atoi(key)
		if err != nil || i < 0 || i >= len(geos) {
			return map[string]interface{}{"ok": false, "error": "invalid monitor"}
		}
		g := geos[i]
		runtime.WindowSetPosition(a.ctx, g.x, g.y)
		return map[string]interface{}{"ok": true, "monitor": key}
	}
	if screens, err := runtime.ScreenGetAll(a.ctx); err == nil {
		i, perr := strconv.Atoi(key)
		if perr != nil || i < 0 || i >= len(screens) {
			return map[string]interface{}{"ok": false, "error": "invalid monitor"}
		}
	}
	return map[string]interface{}{"ok": true, "monitor": key}
}
