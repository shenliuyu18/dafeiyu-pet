package main

import (
	"encoding/json"
	"fmt"
	"runtime"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	wmApp          = 0x8000
	wmTrayCallback = wmApp + 1
	wmTrayMenu     = wmApp + 2
	wmTrayRetry    = wmApp + 3
	nifMessage     = 0x00000001
	nifIcon        = 0x00000002
	nifTip         = 0x00000004
	nifInfo        = 0x00000010
	nimAdd         = 0x00000000
	nimModify      = 0x00000001
	nimDelete      = 0x00000002
	imageIcon      = 1
	lrLoadFromFile = 0x00000010
	lrDefaultSize  = 0x00000040
	mfString       = 0x00000000
	mfSeparator    = 0x00000800
	mfChecked      = 0x00000008
	tpmRightButton = 0x00000002
	tpmReturnCmd   = 0x00000100
	tpmNoNotify    = 0x00000080
	niifInfo       = 0x00000001
	niifWarning    = 0x00000002
	niifError      = 0x00000003
	wmDestroy      = 0x0002
	idiApplication = 32512
)

var (
	shell32                    = windows.NewLazySystemDLL("shell32.dll")
	procShellNotifyIcon        = shell32.NewProc("Shell_NotifyIconW")
	procShellNotifyIconGetRect = shell32.NewProc("Shell_NotifyIconGetRect")
	procRegisterWindowMessage  = user32.NewProc("RegisterWindowMessageW")
	procLoadImageW             = user32.NewProc("LoadImageW")
	procLoadIconW              = user32.NewProc("LoadIconW")
	procRegisterClassEx        = user32.NewProc("RegisterClassExW")
	procCreateWindowEx         = user32.NewProc("CreateWindowExW")
	procDefWindowProc          = user32.NewProc("DefWindowProcW")
	procGetMessage             = user32.NewProc("GetMessageW")
	procTranslateMessage       = user32.NewProc("TranslateMessage")
	procDispatchMessage        = user32.NewProc("DispatchMessageW")
	procPostQuitMessage        = user32.NewProc("PostQuitMessage")
	procCreatePopupMenu        = user32.NewProc("CreatePopupMenu")
	procAppendMenu             = user32.NewProc("AppendMenuW")
	procTrackPopupMenu         = user32.NewProc("TrackPopupMenu")
	procDestroyMenu            = user32.NewProc("DestroyMenu")
	procGetModuleHandle        = kernel32.NewProc("GetModuleHandleW")
	procSetForeground          = user32.NewProc("SetForegroundWindow")
	procPostMessage            = user32.NewProc("PostMessageW")

	trayWndProcCallback uintptr
	trayInst            *Tray
	trayClassName       = "DafeiyuTrayWindow"
)

type wndClassEx struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     uintptr
	hIcon         uintptr
	hCursor       uintptr
	hbrBackground uintptr
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       uintptr
}

type msgStruct struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	pt      POINT
}

type notifyIconData struct {
	cbSize           uint32
	hWnd             uintptr
	uID              uint32
	uFlags           uint32
	uCallbackMessage uint32
	hIcon            uintptr
	szTip            [128]uint16
	dwState          uint32
	dwStateMask      uint32
	szInfo           [256]uint16
	uTimeout         uint32
	szInfoTitle      [64]uint16
	dwInfoFlags      uint32
	guidItem         [16]byte
	hBalloonIcon     uintptr
}

type notifyIconIdentifier struct {
	cbSize   uint32
	hWnd     uintptr
	uID      uint32
	guidItem [16]byte
}

type Tray struct {
	app  *App
	mu   sync.Mutex
	hwnd uintptr
	nid  notifyIconData
	icon uintptr

	taskbarCreated uintptr
	retryScheduled bool
	retryDelay     time.Duration
}

const (
	trayRetryMin = 400 * time.Millisecond
	trayRetryMax = 5 * time.Second
)

func nextTrayRetryDelay(prev time.Duration) time.Duration {
	if prev == 0 {
		return trayRetryMin
	}
	next := prev * 2
	if next > trayRetryMax {
		return trayRetryMax
	}
	return next
}

const trayBroadcastDrainTimeout = 3500 * time.Millisecond

type trayBroadcastQueue struct {
	mu      sync.Mutex
	pending string
	running bool
	closed  bool
	wg      sync.WaitGroup
	send    func(string)
}

func newTrayBroadcastQueue(send func(string)) *trayBroadcastQueue {
	return &trayBroadcastQueue{send: send}
}

func (q *trayBroadcastQueue) enqueue(cmd string) {
	q.mu.Lock()
	if q.closed {
		q.mu.Unlock()
		return
	}
	q.pending = cmd
	if q.running {
		q.mu.Unlock()
		return
	}
	q.running = true
	q.wg.Add(1)
	q.mu.Unlock()
	go q.run()
}

func (q *trayBroadcastQueue) run() {
	defer q.wg.Done()
	for {
		q.mu.Lock()
		cmd := q.pending
		q.pending = ""
		if cmd == "" {
			q.running = false
			q.mu.Unlock()
			return
		}
		q.mu.Unlock()
		q.send(cmd)
	}
}

func (q *trayBroadcastQueue) close(timeout time.Duration) bool {
	q.mu.Lock()
	q.closed = true
	q.mu.Unlock()
	done := make(chan struct{})
	go func() {
		q.wg.Wait()
		close(done)
	}()
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case <-done:
		return true
	case <-timer.C:
		return false
	}
}

func (a *App) queueTrayBroadcast(cmd string) {
	a.mu.Lock()
	if a.quitting {
		a.mu.Unlock()
		return
	}
	if a.trayBroadcast == nil {
		a.trayBroadcast = newTrayBroadcastQueue(broadcast)
	}
	q := a.trayBroadcast
	a.mu.Unlock()
	q.enqueue(cmd)
}

func (a *App) closeTrayBroadcast() {
	a.mu.Lock()
	q := a.trayBroadcast
	a.mu.Unlock()
	if q != nil && !q.close(trayBroadcastDrainTimeout) {
		crashLog("tray-broadcast", "drain timeout")
	}
}

func utf16Copy(dst []uint16, s string) {
	u, _ := syscall.UTF16FromString(s)
	if len(u) > len(dst) {
		u = u[:len(dst)]
		u[len(u)-1] = 0
	}
	copy(dst, u)
}

func (t *Tray) wndProc(hwnd, msg, wp, lp uintptr) uintptr {
	if msg == wmTrayMenu {
		t.showMenu()
		return 0
	}
	if msg == wmTrayRetry {
		t.mu.Lock()
		t.retryScheduled = false
		t.mu.Unlock()
		t.addIcon()
		return 0
	}
	if t.taskbarCreated != 0 && msg == t.taskbarCreated {
		// Explorer 重启 / 登录较晚时任务栏会重建，旧注册随之失效，必须重新添加。
		t.mu.Lock()
		t.retryScheduled = false
		t.retryDelay = 0
		t.mu.Unlock()
		t.app.mu.Lock()
		t.app.trayReady = false
		t.app.mu.Unlock()
		if !t.addIcon() {
			crashLog("tray", "re-add failed after TaskbarCreated")
		}
		return 0
	}
	if msg == wmTrayCallback {
		mouse := uint32(lp) & 0xffff
		switch mouse {
		case 0x0202: // WM_LBUTTONUP
			t.app.toggleVisible()
			return 0
		case 0x0205: // WM_RBUTTONUP
			t.showMenu()
			return 0
		case 0x0400: // NIN_BALLOONUSERCLICK
			t.app.showInactive()
			return 0
		}
	}
	if msg == wmDestroy {
		procPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := procDefWindowProc.Call(hwnd, msg, wp, lp)
	return r
}

func (a *App) startTray() {
	t := &Tray{app: a}
	a.mu.Lock()
	a.tray = t
	a.mu.Unlock()
	t.run()
	a.mu.Lock()
	if a.tray == t {
		a.tray = nil
		a.trayReady = false
	}
	a.mu.Unlock()
	if trayInst == t {
		trayInst = nil
	}
}

// ensureTray 只在主实例上创建托盘；副实例由 instanceLoop 决定是否接管。
func (a *App) ensureTray() {
	a.mu.Lock()
	if a.tray != nil || a.trayStarting {
		a.mu.Unlock()
		return
	}
	a.trayStarting = true
	a.mu.Unlock()
	go func() {
		a.startTray()
		a.mu.Lock()
		a.trayStarting = false
		a.mu.Unlock()
	}()
}

func (t *Tray) run() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hInst, _, _ := procGetModuleHandle.Call(0)
	cn, _ := syscall.UTF16PtrFromString(trayClassName)
	if trayWndProcCallback == 0 {
		trayWndProcCallback = syscall.NewCallback(func(hwnd, msg, wp, lp uintptr) uintptr {
			if trayInst != nil {
				return trayInst.wndProc(hwnd, msg, wp, lp)
			}
			r, _, _ := procDefWindowProc.Call(hwnd, msg, wp, lp)
			return r
		})
	}
	wc := wndClassEx{
		cbSize:        uint32(unsafe.Sizeof(wndClassEx{})),
		lpfnWndProc:   trayWndProcCallback,
		hInstance:     hInst,
		lpszClassName: cn,
	}
	procRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc)))
	hwnd, _, _ := procCreateWindowEx.Call(0, uintptr(unsafe.Pointer(cn)), uintptr(unsafe.Pointer(cn)), 0, 0, 0, 0, 0, 0, 0, hInst, 0)
	if hwnd == 0 {
		return
	}
	tcName, _ := syscall.UTF16PtrFromString("TaskbarCreated")
	t.taskbarCreated, _, _ = procRegisterWindowMessage.Call(uintptr(unsafe.Pointer(tcName)))
	trayInst = t

	var icon uintptr
	if p, err := t.app.assetFile("icon.ico"); err == nil {
		ip, _ := syscall.UTF16PtrFromString(p)
		icon, _, _ = procLoadImageW.Call(0, uintptr(unsafe.Pointer(ip)), imageIcon, 32, 32, lrLoadFromFile|lrDefaultSize)
	}
	if icon == 0 {
		icon, _, _ = procLoadIconW.Call(0, idiApplication)
	}
	t.mu.Lock()
	t.hwnd = hwnd
	t.icon = icon
	t.nid = notifyIconData{
		hWnd:             hwnd,
		uID:              1,
		uFlags:           nifMessage | nifIcon | nifTip,
		uCallbackMessage: wmTrayCallback,
		hIcon:            icon,
	}
	t.nid.cbSize = uint32(unsafe.Sizeof(t.nid))
	utf16Copy(t.nid.szTip[:], t.app.t("大肥鱼桌宠", "Big Fat Fish Desktop Pet", "大肥魚デスクトップペット"))
	t.mu.Unlock()
	// 登录自启时本进程可能早于 explorer.exe 启动，首次 NIM_ADD 会失败，addIcon 会自动退避重试。
	if !t.addIcon() {
		crashLog("tray", "initial icon add failed; will retry")
	}

	var msg msgStruct
	for {
		r, _, _ := procGetMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		procDispatchMessage.Call(uintptr(unsafe.Pointer(&msg)))
	}
}

func (a *App) stopTray() {
	a.mu.Lock()
	t := a.tray
	a.tray = nil
	a.trayReady = false
	a.mu.Unlock()
	if t == nil {
		return
	}
	t.mu.Lock()
	if t.hwnd != 0 {
		procShellNotifyIcon.Call(nimDelete, uintptr(unsafe.Pointer(&t.nid)))
		procPostMessage.Call(t.hwnd, wmDestroy, 0, 0)
		t.hwnd = 0
	}
	t.retryScheduled = false
	t.mu.Unlock()
	if trayInst == t {
		trayInst = nil
	}
}

// iconExistsLocked 查询当前 hWnd/uID 的图标是否还在任务栏上（调用方需持有 t.mu）。
func (t *Tray) iconExistsLocked() bool {
	id := notifyIconIdentifier{cbSize: uint32(unsafe.Sizeof(notifyIconIdentifier{})), hWnd: t.nid.hWnd, uID: t.nid.uID}
	var rc [4]int32
	r, _, _ := procShellNotifyIconGetRect.Call(uintptr(unsafe.Pointer(&id)), uintptr(unsafe.Pointer(&rc)))
	return r == 0
}

// addIcon 注册托盘图标；失败（任务栏尚未就绪）时按退避延时向托盘窗口投递 wmTrayRetry。
func (t *Tray) addIcon() bool {
	t.mu.Lock()
	if t.hwnd == 0 || t.nid.cbSize == 0 {
		t.mu.Unlock()
		return false
	}
	r, _, _ := procShellNotifyIcon.Call(nimAdd, uintptr(unsafe.Pointer(&t.nid)))
	if r == 0 && t.iconExistsLocked() {
		// 图标其实已在任务栏上（NIM_ADD 对重复项返回失败），视为成功。
		r = 1
	}
	if r != 0 {
		t.retryScheduled = false
		t.retryDelay = 0
		t.mu.Unlock()
		t.app.mu.Lock()
		t.app.trayReady = true
		t.app.mu.Unlock()
		return true
	}
	hwnd := t.hwnd
	if !t.retryScheduled {
		t.retryScheduled = true
		t.retryDelay = nextTrayRetryDelay(t.retryDelay)
		delay := t.retryDelay
		t.mu.Unlock()
		time.AfterFunc(delay, func() {
			procPostMessage.Call(hwnd, wmTrayRetry, 0, 0)
		})
		return false
	}
	t.mu.Unlock()
	return false
}

func (a *App) trayRefresh() {
	a.mu.Lock()
	t := a.tray
	a.mu.Unlock()
	if t == nil {
		return
	}
	tip := a.pomoTooltip()
	t.mu.Lock()
	if t.nid.cbSize == 0 || t.hwnd == 0 {
		t.mu.Unlock()
		return
	}
	utf16Copy(t.nid.szTip[:], tip)
	t.nid.uFlags |= nifTip
	r, _, _ := procShellNotifyIcon.Call(nimModify, uintptr(unsafe.Pointer(&t.nid)))
	t.mu.Unlock()
	if r == 0 {
		// 图标已不在任务栏（启动过早或 Explorer 重启后丢失）→ 重新注册。
		t.addIcon()
	}
}

func (a *App) balloon(kind, title, content string) {
	a.mu.Lock()
	t := a.tray
	a.mu.Unlock()
	if t == nil {
		// 副实例没有托盘：把气泡转交给主实例，避免通知静默丢失。
		if !instanceIsLeader {
			payload, _ := json.Marshal(map[string]string{"title": title, "text": content})
			go func() {
				if leader := leaderSlot(); leader > 0 {
					_, _ = callInstance(leader, "notify", payload)
				}
			}()
		}
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.nid.cbSize == 0 {
		return
	}
	n := t.nid
	utf16Copy(n.szInfoTitle[:], title)
	utf16Copy(n.szInfo[:], content)
	n.dwInfoFlags = niifInfo
	if kind == "error" {
		n.dwInfoFlags = niifWarning
	} else if kind == "truncated" {
		n.dwInfoFlags = niifError
	}
	n.uTimeout = 10000
	n.uFlags |= nifInfo
	procShellNotifyIcon.Call(nimModify, uintptr(unsafe.Pointer(&n)))
}

func (t *Tray) showMenu() {
	var pt POINT
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	menu, _, _ := procCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer procDestroyMenu.Call(menu)
	a := t.app
	visible := a.windowVisible()
	add := func(id int, label string) {
		u, _ := syscall.UTF16PtrFromString(label)
		procAppendMenu.Call(menu, mfString, uintptr(id), uintptr(unsafe.Pointer(u)))
	}
	sep := func() { procAppendMenu.Call(menu, mfSeparator, 0, 0) }
	// 带勾选的菜单项（用于可以开关的选项）
	addCheck := func(id int, label string, checked bool) {
		flags := uintptr(mfString)
		if checked {
			flags |= mfChecked
		}
		u, _ := syscall.UTF16PtrFromString(label)
		procAppendMenu.Call(menu, flags, uintptr(id), uintptr(unsafe.Pointer(u)))
	}

	if visible {
		add(1, a.t("🙈  藏起桌宠", "🙈  Hide pet", "🙈  ペットを隠す"))
	} else {
		add(1, a.t("🐟  叫出桌宠", "🐟  Show pet", "🐟  ペットを呼ぶ"))
	}
	slots := aliveSlots()
	count := len(slots)
	if count > 0 {
		for _, s := range slots {
			label := fmt.Sprintf(a.t("🐟  宠物 %d", "🐟  Pet %d", "🐟  ペット %d"), s)
			if s == instanceSlot {
				label += a.t("（这只）", " (this)", "（これ）")
			}
			if name := characterNameOf(s); name != "" {
				label += " · " + name
			}
			add(100+s, label)
		}
		add(20, a.t("🐟＋  再养一只", "🐟＋  Add another pet", "🐟＋  もう1匹"))
		add(21, a.t("👀  全部显示", "👀  Show all", "👀  すべて表示"))
		add(22, a.t("🙈  全部藏起", "🙈  Hide all", "🙈  すべて隠す"))
		sep()
	}
	add(2, a.t("🍚  投喂", "🍚  Feed", "🍚  ご飯をあげる"))
	if a.pomoRunning() {
		add(3, fmt.Sprintf(a.t("🍅  结束专注（剩 %s）", "🍅  End focus (%s left)", "🍅  集中を終了（残り %s）"), clockLeft(a.pomoStatusRemaining())))
	} else {
		add(3, fmt.Sprintf(a.t("🍅  开始专注 %d 分钟", "🍅  Start a %d-minute focus", "🍅  %d分の集中を開始"), a.pomoMinutes()))
	}
	add(4, a.t("🎬  选个动作…", "🎬  Pick an action…", "🎬  アクションを選ぶ…"))
	if a.ledgerOn() {
		add(5, a.trayLedgerLabel())
	}
	sep()
	add(6, a.t("⚙️  设置", "⚙️  Settings", "⚙️  設定"))
	add(7, a.t("📊  看看状态", "📊  Status", "📊  状態を見る"))
	// 只在 Win10（< 22621）出现：那里的「背景发虚」修复靠清 AccentPolicy 实现，
	// 留一个能当场取消的开关，万一某台机器因此黑屏，用户两下点击就能自救。
	exitLabel := a.t("退出", "Exit", "終了")
	if count > 1 {
		exitLabel = a.t("关闭这只", "Close this pet", "このペットを閉じる")
		add(23, a.t("❌  全部退出", "❌  Quit all", "❌  すべて終了"))
	}
	if windowsBuildNumber() < backdropBuildThreshold {
		addCheck(8, a.t("🩹  修复 Win10 背景发虚（黑屏就取消勾选）", "🩹  Fix Win10 blur (uncheck if screen goes black)", "🩹  Win10の背景ぼやけを修正（黒画面なら解除）"), a.getBool("blurFix", true))
		add(10, exitLabel)
	} else {
		add(9, exitLabel)
	}
	procSetForeground.Call(t.hwnd)
	cmd, _, _ := procTrackPopupMenu.Call(menu, tpmReturnCmd|tpmNoNotify|tpmRightButton, uintptr(pt.X), uintptr(pt.Y), 0, t.hwnd, 0)
	switch cmd {
	case 1:
		a.toggleVisible()
	case 2:
		a.doFeed()
	case 3:
		if a.pomoRunning() {
			a.stopPomodoro()
		} else {
			a.startPomodoro()
		}
	case 4:
		a.showInactive()
		a.emit("show-picker", nil)
	case 5:
		// 不能在这个（托盘窗口）线程同步查账本：HTTP 最长 9 秒，
		// 期间托盘整个卡死，用户会误以为“退出卡住”。改到后台，结果用事件回填。
		l := a.ledgerSnapshot()
		if l != nil {
			a.emit("show-usage", l)
		}
		go func() {
			if cur := a.refreshUsage(); cur != nil {
				a.emit("show-usage", cur)
			}
		}()
	case 6:
		a.showInactive()
		a.emit("show-settings", nil)
	case 7:
		a.showInactive()
		a.emit("show-status", nil)
	case 8:
		a.toggleBlurFix()
	case 9, 10:
		a.Quit()
	case 20:
		if r := a.SpawnInstance(); !boolv(r["ok"], false) && strv(r["code"], "") == "LIMIT" {
			infoBox(strv(r["error"], ""))
		}
	case 21:
		a.showInactive()
		a.queueTrayBroadcast("show")
	case 22:
		a.hideWindow()
		a.queueTrayBroadcast("hide")
	case 23:
		a.QuitAll()
	default:
		if cmd >= 101 && cmd <= 100+maxInstances {
			target := int(cmd) - 100
			if target == instanceSlot {
				a.toggleVisible()
			} else {
				_, _ = callInstance(target, "toggle", nil)
			}
		}
	}
}

func (a *App) toggleVisible() {
	if a.windowVisible() {
		a.hideWindow()
	} else {
		a.showInactive()
	}
}

func (a *App) pomoRunning() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.pomo.running
}

func (a *App) pomoStatusRemaining() int64 {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.pomo.running {
		return 0
	}
	left := time.Until(a.pomo.endsAt)
	if left < 0 {
		return 0
	}
	return left.Milliseconds()
}

func clockLeft(ms int64) string {
	total := int((ms + 999) / 1000)
	return fmt.Sprintf("%02d:%02d", total/60, total%60)
}

func (a *App) trayLedgerLabel() string {
	a.mu.Lock()
	l := a.ledger
	a.mu.Unlock()
	if l == nil {
		return a.t("🍚  白饭账本", "🍚  Rice ledger", "🍚  ご飯帳簿")
	}
	short := strv(l["providerShort"], "API")
	if rows, ok := l["rows"].([]map[string]string); ok && len(rows) > 0 && rows[0]["value"] != "" {
		return "🍚  " + short + " " + rows[0]["value"]
	}
	return "🍚  " + short
}
