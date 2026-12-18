//go:build !windows

package main

// 非 Windows（macOS / Linux）电源状态与休眠唤醒自愈，与 Windows power.go 对齐：
// - 电源状态：Linux 读 /sys/class/power_supply，macOS 读 pmset -g batt；
// - 唤醒检测：用 wall clock 与单调时钟的差值识别「系统睡眠后恢复」（跨平台、无需系统 API）；
// - 恢复自愈：唤醒后向前端发 power-resume 并等待 ack，超时则用 --resume-restart-helper 重启本槽位。

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"strings"
	"time"
)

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
	if a.state != nil {
		mode = normalizePowerSave(strv(a.state["powerSave"], "auto"))
	}
	onAC, known := a.powerOnAC, a.powerKnown
	a.mu.Unlock()
	// 启动后首帧前 state 里的电源状态可能还没被轮询写入：这里同步读一次，
	// 保证前端 init 拿到的就是真实电源状态（macOS 读 pmset，Linux 读 sysfs）。
	if !known {
		if liveAC, liveKnown := currentPowerStatus(); liveKnown {
			a.mu.Lock()
			if !a.powerKnown {
				a.powerOnAC, a.powerKnown = liveAC, liveKnown
			}
			onAC, known = a.powerOnAC, a.powerKnown
			a.mu.Unlock()
		}
	}
	return map[string]interface{}{
		"mode":   mode,
		"onAC":   onAC,
		"known":  known,
		"saving": powerSavingActive(mode, onAC, known),
	}
}

// parsePmsetPower 解析 macOS `pmset -g batt` 首行：
//
//	Now drawing from 'AC Power' / Now drawing from 'Battery Power'
func parsePmsetPower(out string) (onAC bool, known bool) {
	first := strings.SplitN(out, "\n", 2)[0]
	switch {
	case strings.Contains(first, "'AC Power'"):
		return true, true
	case strings.Contains(first, "'Battery Power'"):
		return false, true
	default:
		return true, false
	}
}

func currentPowerStatus() (bool, bool) {
	if goruntime.GOOS == "darwin" {
		out, err := exec.Command("pmset", "-g", "batt").Output()
		if err != nil {
			return true, false
		}
		return parsePmsetPower(string(out))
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

func (a *App) refreshPowerStatus(force bool) {
	onAC, known := currentPowerStatus()
	a.mu.Lock()
	changed := force || onAC != a.powerOnAC || known != a.powerKnown
	mode := "auto"
	if a.state != nil {
		mode = normalizePowerSave(strv(a.state["powerSave"], "auto"))
	}
	prevSaving := powerSavingActive(mode, a.powerOnAC, a.powerKnown)
	a.powerOnAC, a.powerKnown = onAC, known
	saving := powerSavingActive(mode, onAC, known)
	a.mu.Unlock()
	if changed || saving != prevSaving {
		a.emit("power-mode", a.PowerStatus())
	}
}

func (a *App) startPowerStatusLoop() {
	go func() {
		a.refreshPowerStatus(true)
		t := time.NewTicker(30 * time.Second)
		defer t.Stop()
		for range t.C {
			a.refreshPowerStatus(false)
		}
	}()
}

// startPowerMonitor 检测休眠唤醒：系统睡眠期间单调时钟（Linux CLOCK_MONOTONIC / macOS
// mach_absolute_time）不走，而墙上时钟照走，因此两者差值突增即说明刚经历了一次睡眠。
func startPowerMonitor(a *App) {
	go func() {
		prevWall := time.Now().Round(0)
		prevMono := time.Now()
		t := time.NewTicker(5 * time.Second)
		defer t.Stop()
		for range t.C {
			now := time.Now()
			wallDelta := now.Round(0).Sub(prevWall)
			monoDelta := now.Sub(prevMono)
			prevWall = now.Round(0)
			prevMono = now
			if wallDelta-monoDelta > 10*time.Second {
				a.scheduleResumeCheck()
			}
		}
	}()
}

func (a *App) scheduleResumeCheck() {
	if !a.getBool("safeResume", true) {
		return
	}
	a.mu.Lock()
	if a.quitting || a.hidden || a.fsHidden || a.resumeChecking {
		a.mu.Unlock()
		return
	}
	if time.Since(a.lastResumeCheck) < 5*time.Second {
		a.mu.Unlock()
		return
	}
	a.lastResumeCheck = time.Now()
	a.resumeChecking = true
	a.mu.Unlock()

	go func() {
		time.Sleep(1500 * time.Millisecond)
		a.resumeHealthCheck()
		a.mu.Lock()
		a.resumeChecking = false
		a.mu.Unlock()
	}()
}

func (a *App) resumeHealthCheck() {
	if !a.getBool("safeResume", true) {
		return
	}
	a.mu.Lock()
	hidden, fsHidden, quitting, petInit, shown := a.hidden, a.fsHidden, a.quitting, a.petInit, a.shown
	a.mu.Unlock()
	if quitting || hidden || fsHidden || !petInit || !shown {
		return
	}
	// 休眠期间可能换了分辨率 / 显示器：沿用当前工作区（尊重用户选的显示器），
	// 工作区还没建立时才重铺，然后把桌宠夹回可见范围。
	a.mu.Lock()
	wa := a.workArea
	px, py, ps := a.petX, a.petY, a.petScale
	a.mu.Unlock()
	if wa.Right-wa.Left <= 0 || wa.Bottom-wa.Top <= 0 {
		a.fillWorkArea()
		a.mu.Lock()
		wa = a.workArea
		a.mu.Unlock()
	}
	ww := float64(wa.Right - wa.Left)
	wh := float64(wa.Bottom - wa.Top)
	if ps <= 0 {
		ps = 1
	}
	if ww > 0 && wh > 0 {
		if px > ww-80*ps {
			px = ww - 80*ps
		}
		if py > wh-80*ps {
			py = wh - 80*ps
		}
		if px < 0 {
			px = 0
		}
		if py < 0 {
			py = 0
		}
	}
	a.mu.Lock()
	a.petX, a.petY = px, py
	seq := a.powerSeq + 1
	a.powerSeq = seq
	a.powerAckAt = time.Time{}
	a.mu.Unlock()
	a.updateWindowRegion(true)

	started := time.Now()
	a.emit("power-resume", map[string]interface{}{"seq": seq, "x": px, "y": py, "scale": ps})
	go func() {
		time.Sleep(3 * time.Second)
		a.mu.Lock()
		ack, cur, hidden, fsHidden := a.powerAckAt, a.powerSeq, a.hidden, a.fsHidden
		a.mu.Unlock()
		if cur != seq || hidden || fsHidden || ack.After(started) {
			return
		}
		a.restartAfterResume("唤醒后前端未响应")
	}()
}

func (a *App) PowerAck(seq int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if seq == a.powerSeq {
		a.powerAckAt = time.Now()
	}
}

func (a *App) restartAfterResume(reason string) {
	if !a.getBool("safeResume", true) {
		return
	}
	now := nowMillis()
	a.mu.Lock()
	if a.quitting || a.hidden || a.fsHidden {
		a.mu.Unlock()
		return
	}
	last := int64(num(a.state["lastResumeRestart"]))
	if last > 0 && now-last < 5*60*1000 {
		a.mu.Unlock()
		crashLog("power", reason+"（5 分钟内已重启过，跳过）")
		return
	}
	a.state["lastResumeRestart"] = now
	a.mu.Unlock()

	crashLog("power", reason+"，准备重启")
	a.saveStateNow()
	exe := selfLaunchPath()
	if exe == "" {
		return
	}
	cmd := exec.Command(exe, instanceLaunchArgs(fmt.Sprintf("--resume-restart-helper --slot=%d", instanceSlot))...)
	cmd.SysProcAttr = detachProcAttr()
	if err := cmd.Start(); err != nil {
		crashLog("power", "启动重启器失败: "+err.Error())
		return
	}
	a.Quit()
	time.AfterFunc(2*time.Second, func() { os.Exit(0) })
}
