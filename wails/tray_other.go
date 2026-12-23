//go:build !windows

package main

// 非 Windows 托盘实现：Linux 走 D-Bus StatusNotifierItem（纯 Go，无需 cgo），
// macOS 走原生 NSStatusItem，由 fyne.io/systray 统一封装。
// 与 Windows 托盘（tray_windows.go）保持同一套菜单语义，Windows 侧不受影响。

import (
	"fmt"
	"sync"
	"time"

	"fyne.io/systray"
)

var (
	trayStartOnce sync.Once
	trayQuitOnce  sync.Once

	trayShowItem   *systray.MenuItem
	trayFeedItem   *systray.MenuItem
	trayPomoItem   *systray.MenuItem
	trayPickItem   *systray.MenuItem
	trayLedgerItem *systray.MenuItem
	traySettings   *systray.MenuItem
	trayStatusItem *systray.MenuItem
	traySpawnItem  *systray.MenuItem
	trayShowAll    *systray.MenuItem
	trayHideAll    *systray.MenuItem
	trayQuitAll    *systray.MenuItem
	trayExitItem   *systray.MenuItem
	// 与 Windows 托盘对齐：逐只宠物列表（显示形象名，点击切换该只显示/隐藏）。
	trayPetItems [maxInstances]*systray.MenuItem
)

// startTray 启动系统托盘。RunWithExternalLoop 只注册、不接管主循环，
// 由 Wails（GTK/AppKit）继续持有事件循环，避免和窗口事件循环冲突。
func (a *App) startTray() {
	trayStartOnce.Do(func() {
		start, _ := systray.RunWithExternalLoop(a.onTrayReady, func() {})
		if start != nil {
			trayStartOnMain(start)
		}
	})
}

// ensureTray 非 Windows 下进程自带托盘（单实例），直接启动即可。
func (a *App) ensureTray() {
	a.startTray()
}

func (a *App) onTrayReady() {
	if icon, err := readAsset("assets/logo.png"); err == nil && len(icon) > 0 {
		systray.SetIcon(icon)
	}
	systray.SetTooltip(a.t("大肥鱼桌宠", "Dafeiyu Pet", "大肥魚ペット"))

	trayShowItem = systray.AddMenuItem(a.trayShowLabel(), a.t("显示或隐藏桌宠", "Show or hide the pet", "ペットの表示/非表示"))
	for i := 0; i < maxInstances; i++ {
		slot := i + 1
		it := systray.AddMenuItem(fmt.Sprintf(a.t("🐟  宠物 %d", "🐟  Pet %d", "🐟  ペット %d"), slot), a.t("显示或隐藏这只桌宠", "Show or hide this pet", "このペットの表示/非表示"))
		trayPetItems[i] = it
		it.Hide()
		go a.trayClickLoop(it, func() { a.trayPetClick(slot) })
	}
	trayFeedItem = systray.AddMenuItem(a.t("🍚  投喂", "🍚  Feed", "🍚  ご飯をあげる"), "")
	trayPomoItem = systray.AddMenuItem(a.trayPomoLabel(), "")
	trayPickItem = systray.AddMenuItem(a.t("🎬  选个动作…", "🎬  Pick an action…", "🎬  アクションを選ぶ…"), "")
	trayLedgerItem = systray.AddMenuItem(a.trayLedgerLabel(), "")
	if !a.ledgerOn() {
		trayLedgerItem.Hide()
	}
	systray.AddSeparator()
	traySettings = systray.AddMenuItem(a.t("⚙️  设置", "⚙️  Settings", "⚙️  設定"), "")
	trayStatusItem = systray.AddMenuItem(a.t("📊  看看状态", "📊  Status", "📊  状態を見る"), "")
	systray.AddSeparator()
	traySpawnItem = systray.AddMenuItem(a.t("🐟＋  再养一只", "🐟＋  Add another pet", "🐟＋  もう1匹"), "")
	trayShowAll = systray.AddMenuItem(a.t("👀  全部显示", "👀  Show all", "👀  すべて表示"), "")
	trayHideAll = systray.AddMenuItem(a.t("🙈  全部藏起", "🙈  Hide all", "🙈  すべて隠す"), "")
	trayQuitAll = systray.AddMenuItem(a.t("❌  全部退出", "❌  Quit all", "❌  すべて終了"), "")
	trayExitItem = systray.AddMenuItem(a.t("退出", "Exit", "終了"), "")

	go a.trayClickLoop(trayShowItem, func() { a.toggleVisible() })
	go a.trayClickLoop(trayFeedItem, func() { a.doFeed() })
	go a.trayClickLoop(trayPomoItem, func() {
		if a.pomoRunning() {
			a.stopPomodoro()
		} else {
			a.startPomodoro()
		}
	})
	go a.trayClickLoop(trayPickItem, func() {
		a.showInactive()
		a.emit("show-picker", nil)
	})
	go a.trayClickLoop(trayLedgerItem, func() {
		l := a.ledgerSnapshot()
		if l != nil {
			a.emit("show-usage", l)
		}
		go func() {
			if cur := a.refreshUsage(); cur != nil {
				a.emit("show-usage", cur)
			}
		}()
	})
	go a.trayClickLoop(traySettings, func() {
		a.showInactive()
		a.emit("show-settings", nil)
	})
	go a.trayClickLoop(trayStatusItem, func() {
		a.showInactive()
		a.emit("show-status", nil)
	})
	go a.trayClickLoop(traySpawnItem, func() {
		if r := a.SpawnInstance(); !boolv(r["ok"], false) && strv(r["code"], "") == "LIMIT" {
			a.balloon("question", a.displayName(), strv(r["error"], ""))
		}
	})
	go a.trayClickLoop(trayShowAll, func() {
		a.showInactive()
		go broadcast("show")
	})
	go a.trayClickLoop(trayHideAll, func() {
		a.hideWindow()
		go broadcast("hide")
	})
	go a.trayClickLoop(trayQuitAll, func() { a.QuitAll() })
	go a.trayClickLoop(trayExitItem, func() { a.Quit() })
	a.trayRefresh()
}

func (a *App) trayPetClick(slot int) {
	if slot == instanceSlot {
		a.toggleVisible()
		return
	}
	if _, err := callInstance(slot, "toggle", nil); err != nil {
		crashLog("tray", fmt.Sprintf("toggle pet %d failed: %v", slot, err))
	}
}

func (a *App) trayClickLoop(item *systray.MenuItem, fn func()) {
	if item == nil {
		return
	}
	for range item.ClickedCh {
		fn()
		a.trayRefresh()
	}
}

func (a *App) trayShowLabel() string {
	if a.windowVisible() {
		return a.t("🙈  藏起桌宠", "🙈  Hide pet", "🙈  ペットを隠す")
	}
	return a.t("🐟  叫出桌宠", "🐟  Show pet", "🐟  ペットを呼ぶ")
}

func (a *App) trayPomoLabel() string {
	if a.pomoRunning() {
		return fmt.Sprintf(a.t("🍅  结束专注（剩 %s）", "🍅  End focus (%s left)", "🍅  集中を終了（残り %s）"), clockLeft(a.pomoStatusRemaining()))
	}
	return a.t("🍅  开始专注", "🍅  Start focus", "🍅  集中を開始")
}

// trayRefresh 把动态状态（显示/隐藏、番茄钟、账本可用性）同步到托盘菜单与提示。
func (a *App) trayRefresh() {
	if trayShowItem != nil {
		trayShowItem.SetTitle(a.trayShowLabel())
	}
	if trayPomoItem != nil {
		if a.pomoRunning() {
			trayPomoItem.SetTitle(fmt.Sprintf(a.t("🍅  结束专注（剩 %s）", "🍅  End focus (%s left)", "🍅  集中を終了（残り %s）"), clockLeft(a.pomoStatusRemaining())))
			trayPomoItem.SetTooltip(clockLeft(a.pomoStatusRemaining()))
		} else {
			trayPomoItem.SetTitle(a.t("🍅  开始专注", "🍅  Start focus", "🍅  集中を開始"))
			trayPomoItem.SetTooltip("")
		}
	}
	// 逐只宠物列表：与 Windows 托盘一致（显示所有存活槽位，标注这只与形象名）。
	slots := aliveSlots()
	alive := map[int]bool{}
	for _, s := range slots {
		alive[s] = true
	}
	for i := 0; i < maxInstances; i++ {
		it := trayPetItems[i]
		if it == nil {
			continue
		}
		slot := i + 1
		if !alive[slot] {
			it.Hide()
			continue
		}
		label := fmt.Sprintf(a.t("🐟  宠物 %d", "🐟  Pet %d", "🐟  ペット %d"), slot)
		if slot == instanceSlot {
			label += a.t("（这只）", " (this)", "（これ）")
		}
		if name := characterNameOf(slot); name != "" {
			label += " · " + name
		}
		it.SetTitle(label)
		it.Show()
	}
	multi := len(slots) > 1
	for _, it := range []*systray.MenuItem{traySpawnItem, trayShowAll, trayHideAll, trayQuitAll} {
		if it == nil {
			continue
		}
		if multi {
			it.Show()
		} else {
			it.Hide()
		}
	}
	if trayExitItem != nil {
		if multi {
			trayExitItem.SetTitle(a.t("关闭这只", "Close this pet", "このペットを閉じる"))
		} else {
			trayExitItem.SetTitle(a.t("退出", "Exit", "終了"))
		}
	}
	if trayLedgerItem != nil {
		if a.ledgerOn() {
			trayLedgerItem.SetTitle(a.trayLedgerLabel())
			trayLedgerItem.Show()
		} else {
			trayLedgerItem.Hide()
		}
	}
	systray.SetTooltip(a.pomoTooltip())
}

func (a *App) stopTray() {
	trayQuitOnce.Do(func() {
		systray.Quit()
	})
}

func (a *App) pomoRunning() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.pomo.running
}

// pomoStatusRemaining 与 Windows 版本语义一致：返回番茄钟剩余毫秒数。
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

// trayLedgerLabel 与 Windows 版本语义一致：托盘上展示账本当前额度摘要。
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
