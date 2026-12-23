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
	if a.ctx == nil {
		return
	}
	if goruntime.GOOS == "darwin" && darwinHideWindowNative() {
		return
	}
	runtime.WindowHide(a.ctx)
}

func (a *App) windowVisible() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return !a.hidden
}

func (a *App) showPetWindow(forced bool) {
	// 单元测试（未启动 Wails）没有 ctx：不触碰原生窗口/主线程 dispatch。
	if a.ctx == nil {
		return
	}
	// macOS / Linux：启动/显示时前台已是全屏应用 → 先不露头，置 fsHidden 等退出全屏后再显示。
	// 这样和 Windows 语义一致（见 win32.go showPetWindowLocked 的 suppress 分支）。
	if a.fullscreenEnabled() {
		active := false
		if goruntime.GOOS == "darwin" {
			active = probeDarwinFullscreen().active
		} else if goruntime.GOOS == "linux" {
			active = probeLinuxFullscreen().active
		}
		if active {
			a.mu.Lock()
			a.hidden = false
			if goruntime.GOOS == "darwin" {
				a.darwinSuppressFullscreenLocked()
			} else {
				a.linuxSuppressFullscreenLocked()
			}
			a.mu.Unlock()
			return
		}
	}
	a.mu.Lock()
	a.hidden = false
	a.shown = true
	a.mu.Unlock()
	// macOS 显示一律走原生 orderFront（不 activate，不抢前台焦点，与 Windows
	// SW_SHOWNOACTIVATE 对齐）；只在找不到窗口时退回 Wails 的 WindowShow。
	// Linux 的 GTK WindowShow 不主动抢焦点，保持 Wails 默认实现。
	shownNative := false
	if goruntime.GOOS == "darwin" {
		shownNative = darwinShowWindowNoActivate()
	}
	if !shownNative && a.ctx != nil {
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

// matchMonitorGeom 严格按 key 查找显示器；legacy 兼容旧版保存的序号 key（Linux 旧实现）。
func matchMonitorGeom(geos []monitorGeom, key string) (monitorGeom, bool) {
	if key == "" {
		return monitorGeom{}, false
	}
	for _, g := range geos {
		if g.key == key {
			return g, true
		}
	}
	for _, g := range geos {
		if g.legacy != "" && g.legacy == key {
			return g, true
		}
	}
	return monitorGeom{}, false
}

// chooseMonitorGeom 按保存的 key 选择显示器；key 为空或失效时回退主屏。
func chooseMonitorGeom(geos []monitorGeom, key string) (monitorGeom, bool) {
	if g, ok := matchMonitorGeom(geos, key); ok {
		return g, true
	}
	var target monitorGeom
	found := false
	for _, g := range geos {
		if g.main {
			target = g
			found = true
		}
	}
	if !found && len(geos) > 0 {
		return geos[0], true
	}
	return target, found
}

// normalizeMonitorSelection 把保存的 key（含旧序号 key）归一化为当前 key；
// 主屏归一化为 ""（跟随主屏），失效 key 返回 ""。
func normalizeMonitorSelection(geos []monitorGeom, selected string) string {
	if selected == "" || len(geos) == 0 {
		return ""
	}
	if g, ok := matchMonitorGeom(geos, selected); ok {
		if g.main {
			return ""
		}
		return g.key
	}
	return ""
}

// geomDiffers 判断当前工作区与目标显示器几何是否不同（宽高与原点都比，避免同尺寸换屏漏检）。
func geomDiffers(wa RECT, g monitorGeom) bool {
	return int32(g.x) != wa.Left || int32(g.y) != wa.Top ||
		int32(g.w) != wa.Right-wa.Left || int32(g.h) != wa.Bottom-wa.Top
}

// fillWorkArea 把窗口铺到选中显示器（默认主屏）的工作区。
// 优先用平台几何（Linux xrandr / macOS NSScreen）拿到真实原点坐标；
// 拿不到时退回 Wails 的屏幕尺寸，单屏场景按 (0,0) 处理。
func (a *App) fillWorkArea() {
	if a.ctx == nil {
		return
	}
	if geos := platformMonitorGeom(); len(geos) > 0 {
		target, _ := chooseMonitorGeom(geos, a.getString("monitor", ""))
		a.applyGeom(target)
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
	a.applyGeom(monitorGeom{key: "0", x: 0, y: 0, w: w, h: h, main: true})
}

// applyGeom 把窗口铺到指定几何并同步工作区。
func (a *App) applyGeom(g monitorGeom) {
	runtime.WindowSetPosition(a.ctx, g.x, g.y)
	runtime.WindowSetSize(a.ctx, g.w, g.h)
	scale := platformDisplayScale()
	if scale <= 0 {
		scale = 1
	}
	a.mu.Lock()
	a.workArea = RECT{Left: int32(g.x), Top: int32(g.y), Right: int32(g.x + g.w), Bottom: int32(g.y + g.h)}
	a.dpi = scale // Linux 为 GTK 逻辑缩放（GDK_SCALE），XShape 需要把 CSS 命中盒换算成物理像素
	a.mu.Unlock()
}

// moveToGeom 切屏：铺窗口 + 把宠物坐标夹回新工作区 + 通知前端。
func (a *App) moveToGeom(g monitorGeom) {
	a.applyGeom(g)
	a.mu.Lock()
	ww, wh := float64(g.w), float64(g.h)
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
	px, py := a.petX, a.petY
	a.mu.Unlock()
	a.updateWindowRegion(true)
	a.emit("monitor-changed", map[string]interface{}{
		"x": px, "y": py, "w": g.w, "h": g.h,
	})
}

// cursorLoop 与 Windows 对齐：每隔 2 秒核对当前显示器尺寸，分辨率/显示器变更后重铺工作区；
// 顺带做窗口自愈巡检（置顶/可见性），并启动平台鼠标跟踪协程（cursor 事件）。
func (a *App) cursorLoop() {
	a.startCursorEvents()
	for {
		time.Sleep(2 * time.Second)
		a.mu.Lock()
		quitting := a.quitting
		wa := a.workArea
		ctx := a.ctx
		a.mu.Unlock()
		if quitting {
			return
		}
		if ctx == nil {
			continue
		}
		if a.selfHealWindow() {
			a.updateWindowRegion(true)
		}
		if geos := platformMonitorGeom(); len(geos) > 0 {
			target, _ := chooseMonitorGeom(geos, a.getString("monitor", ""))
			// 宽高相同但原点不同（同尺寸副屏在左/上方）也必须重铺，否则窗口停在屏外旧坐标。
			if target.w > 0 && target.h > 0 && geomDiffers(wa, target) {
				a.moveToGeom(target)
			}
			continue
		}
		screens, err := runtime.ScreenGetAll(ctx)
		if err != nil || len(screens) == 0 {
			continue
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
			continue
		}
		if int32(w) != wa.Right-wa.Left || int32(h) != wa.Bottom-wa.Top {
			a.fillWorkArea()
			a.updateWindowRegion(true)
		}
	}
}

// maybeTrimWebviewMemory 非 Windows 无对应实现：WebKit 的渲染/解码在独立子进程里，
// 系统没有公开接口从外部回收其工作集（WKWebView / WebKitGTK 均无公开 trim API）；
// Go 堆会由 releaseMemory 的 FreeOSMemory 回收。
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

func (a *App) DebugState() map[string]interface{} {
	a.mu.Lock()
	out := map[string]interface{}{
		"platform":    goruntime.GOOS,
		"slot":        instanceSlot,
		"visible":     !a.hidden,
		"regionBoxes": a.regionBoxes,
		"hitBox":      a.hitBox,
		"dpi":         a.dpi,
		"workArea":    a.workArea,
		"fsHidden":    a.fsHidden,
		"panelOpen":   a.panelOpen,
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

// 全屏避让在平台文件里实现：Linux/X11 见 fullscreen_linux.go，macOS 见 fullscreen_darwin.go。
// 窗口自愈 selfHealWindow 见 region_darwin.go（原生 NSWindow 巡检）与 region_linux.go。

// ReportVisualStall 非 Windows 没有 DWM cloak / 窗口样式可查；记录现场供诊断包定位，
// 前端对视频卡帧的自愈逻辑与 Windows 共用。
func (a *App) ReportVisualStall(kind, detail string) {
	if kind == "" {
		kind = "stall"
	}
	a.mu.Lock()
	hidden, fsHidden, panel, drag := a.hidden, a.fsHidden, a.panelOpen, a.dragging
	wa := a.workArea
	boxes := len(a.regionBoxes)
	px, py, ps := a.petX, a.petY, a.petScale
	a.mu.Unlock()
	crashLog("visual-"+kind, fmt.Sprintf(
		"detail=%s hidden=%v fsHidden=%v panel=%v drag=%v work=%d,%d,%d,%d pos=%.0f,%.0f scale=%.2f boxes=%d win=%s",
		detail, hidden, fsHidden, panel, drag, wa.Left, wa.Top, wa.Right, wa.Bottom, px, py, ps, boxes, platformWindowInfo()))
}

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
	exe := selfLaunchPath()
	if exe == "" {
		return fmt.Errorf("cannot resolve executable path")
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	var content string
	if goruntime.GOOS == "darwin" {
		esc := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(exe)
		content = fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
  <key>Label</key><string>com.shenliuyu.dafeiyu%s</string>
  <key>ProgramArguments</key><array><string>%s</string><string>--restore-session</string></array>
  <key>RunAtLoad</key><true/>
</dict></plist>
`, autostartSuffix(), esc)
	} else {
		content = fmt.Sprintf("[Desktop Entry]\nType=Application\nName=%s\nExec=\"%s\" --restore-session\nX-GNOME-Autostart-enabled=true\nTerminal=false\n", appName(), exe)
	}
	return os.WriteFile(p, []byte(content), 0o644)
}

func (a *App) autostartTaskExists() bool {
	_, err := os.Stat(autostartPath())
	return err == nil
}

func (a *App) cleanLegacyRunEntries() {}

func (a *App) AutostartStatus() map[string]interface{} {
	return map[string]interface{}{"enabled": a.getBool("autoStart", false), "task": a.autostartTaskExists(), "name": appName(), "supported": true}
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
	key, legacy, label string
	x, y, w, h         int
	main               bool
}

func (a *App) MonitorList() map[string]interface{} {
	a.mu.Lock()
	selected := ""
	if a.state != nil {
		selected = strv(a.state["monitor"], "")
	}
	a.mu.Unlock()

	monitors := make([]map[string]interface{}, 0, 1)
	if geos := platformMonitorGeom(); len(geos) > 0 {
		selected = normalizeMonitorSelection(geos, selected)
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
	// 选中的显示器可能已被拔掉：校验其仍在列表中，否则回退“跟随主屏”，
	// 避免设置页出现“没有任何当前项”的空选状态。
	if selected != "" {
		found := false
		for _, m := range monitors {
			if strv(m["key"], "") == selected {
				found = true
				break
			}
		}
		if !found {
			selected = ""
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
	if a.ctx == nil {
		return map[string]interface{}{"ok": false, "error": "no context"}
	}
	if geos := platformMonitorGeom(); len(geos) > 0 {
		var target monitorGeom
		var ok bool
		if key == "" {
			target, ok = chooseMonitorGeom(geos, "")
		} else {
			target, ok = matchMonitorGeom(geos, key)
		}
		if !ok {
			return map[string]interface{}{"ok": false, "error": t3("找不到这块显示器，可能已断开", "That monitor is not connected", "そのモニターは接続されていません")}
		}
		saved := ""
		if !target.main {
			saved = target.key
		}
		a.set("monitor", saved)
		a.saveState()
		a.moveToGeom(target)
		a.mu.Lock()
		px, py := a.petX, a.petY
		a.mu.Unlock()
		return map[string]interface{}{"ok": true, "monitor": saved, "x": px, "y": py, "w": target.w, "h": target.h}
	}
	if screens, err := runtime.ScreenGetAll(a.ctx); err == nil {
		i, perr := strconv.Atoi(key)
		if perr != nil || i < 0 || i >= len(screens) {
			return map[string]interface{}{"ok": false, "error": "invalid monitor"}
		}
	}
	return map[string]interface{}{"ok": true, "monitor": key}
}
