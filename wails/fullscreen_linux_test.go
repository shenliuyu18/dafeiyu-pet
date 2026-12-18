//go:build linux && !windows

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func linuxHideFullscreen(t *testing.T, a *App, t0 time.Time) time.Time {
	t.Helper()
	a.linuxFullscreenTickAt(true, true, t0)
	a.linuxFullscreenTickAt(true, true, t0.Add(500*time.Millisecond))
	return t0.Add(500 * time.Millisecond)
}

func linuxRestoreFullscreen(t *testing.T, a *App, last time.Time) {
	t.Helper()
	a.linuxFullscreenTickAt(true, false, last.Add(300*time.Millisecond))
	a.linuxFullscreenTickAt(true, false, last.Add(900*time.Millisecond))
}

func TestLinuxFullscreenTickManualHiddenNotResurrected(t *testing.T) {
	a := &App{}
	a.hidden = true // 用户手动隐藏
	t0 := time.Now()

	a.linuxFullscreenTickAt(true, true, t0)
	a.linuxFullscreenTickAt(true, true, t0.Add(500*time.Millisecond))
	if a.fsHidden {
		t.Fatal("manual hidden must not set fsHidden")
	}
	if !a.hidden {
		t.Fatal("manual hidden flag must stay")
	}

	linuxRestoreFullscreen(t, a, t0.Add(500*time.Millisecond))
	if !a.hidden || a.shown {
		t.Fatal("manual hidden must stay hidden after fullscreen ends")
	}
}

func TestLinuxFullscreenTickHidesAndRestores(t *testing.T) {
	a := &App{state: map[string]interface{}{"fullscreenHide": true}, shown: true}
	t0 := time.Now()

	// 单次命中只累计不隐藏（滞回 confirmTicks=2）
	a.linuxFullscreenTickAt(true, true, t0)
	if a.fsHidden {
		t.Fatal("single fullscreen sample must not hide")
	}
	last := linuxHideFullscreen(t, a, t0)
	if !a.fsHidden {
		t.Fatal("fullscreen should mark fsHidden after confirm ticks")
	}
	if a.hidden {
		t.Fatal("fullscreen hide must not set manual hidden flag")
	}
	if !a.hidden && !a.fsHidden {
		t.Fatal("window must be hidden while fullscreen")
	}

	linuxRestoreFullscreen(t, a, last)
	if a.fsHidden {
		t.Fatal("leaving fullscreen should clear fsHidden")
	}
	if !a.shown || a.hidden {
		t.Fatal("leaving fullscreen should show window when not manually hidden")
	}
}

func TestLinuxFullscreenTickDisabledClearsHidden(t *testing.T) {
	a := &App{state: map[string]interface{}{"fullscreenHide": false}, shown: true}
	a.fsHidden = true
	a.fsDecider.commitHide(time.Now())

	a.linuxFullscreenTickAt(false, false, time.Now())
	if a.fsHidden {
		t.Fatal("disabling fullscreenHide must clear fsHidden")
	}
	if !a.shown {
		t.Fatal("disabling fullscreenHide should restore window")
	}
}

func TestLinuxFullscreenTickManualHideDuringFullscreenStaysHidden(t *testing.T) {
	a := &App{state: map[string]interface{}{"fullscreenHide": true}, shown: true}
	t0 := time.Now()
	last := linuxHideFullscreen(t, a, t0)
	if !a.fsHidden {
		t.Fatal("fullscreen should mark fsHidden")
	}
	a.hidden = true // 全屏隐藏期间用户手动隐藏

	linuxRestoreFullscreen(t, a, last)
	if a.fsHidden {
		t.Fatal("leaving fullscreen should clear fsHidden")
	}
	if a.fsHidden {
		t.Fatal("fsHidden should be cleared")
	}
}

func TestLinuxFullscreenTickBusySkipsHide(t *testing.T) {
	a := &App{panelOpen: true}
	t0 := time.Now()
	a.linuxFullscreenTickAt(true, true, t0)
	a.linuxFullscreenTickAt(true, true, t0.Add(500*time.Millisecond))
	if a.fsHidden {
		t.Fatal("busy (panel open) must not hide for fullscreen")
	}
}

func TestLinuxFullscreenSuppressAtStartup(t *testing.T) {
	a := &App{state: map[string]interface{}{"fullscreenHide": true}, frontendReady: true}
	a.linuxSuppressFullscreenLocked()
	if !a.fsHidden || a.hidden || !a.shown {
		t.Fatalf("suppress should mark fsHidden and skip showing: fsHidden=%v hidden=%v shown=%v", a.fsHidden, a.hidden, a.shown)
	}
	t0 := time.Now()
	a.linuxFullscreenTickAt(true, false, t0)
	a.linuxFullscreenTickAt(true, false, t0.Add(600*time.Millisecond))
	if a.fsHidden || !a.shown || a.hidden {
		t.Fatalf("leaving fullscreen after suppress should restore: fsHidden=%v shown=%v hidden=%v", a.fsHidden, a.shown, a.hidden)
	}
}

func TestLinuxFullscreenDiagnosticsReportsRealState(t *testing.T) {
	a := &App{state: map[string]interface{}{"fullscreenHide": true}}
	t0 := time.Now()
	linuxHideFullscreen(t, a, t0)

	d := a.FullscreenDiagnostics()
	if d["enabled"] != true || d["active"] != true || d["fsHidden"] != true {
		t.Fatalf("diagnostics should reflect real state, got %+v", d)
	}
	if d["signal"] != "x11-ewmh" {
		t.Fatalf("signal should name x11 probe, got %v", d["signal"])
	}
	entries, ok := d["entries"].([]map[string]interface{})
	if !ok || len(entries) == 0 {
		t.Fatalf("entries should record decisions, got %T %v", d["entries"], d["entries"])
	}
	if d["confirmTicks"] != fullscreenConfirmTicks || d["rehideDelayMs"] != fullscreenRehideDelay.Milliseconds() {
		t.Fatalf("diagnostics should expose hysteresis params, got %+v", d)
	}

	a.state["fullscreenHide"] = false
	a.linuxFullscreenTickAt(false, false, t0.Add(time.Second))
	d = a.FullscreenDiagnostics()
	if d["enabled"] != false || d["fsHidden"] != false {
		t.Fatalf("diagnostics should follow disabled state, got %+v", d)
	}
}

func TestLinuxXpropMissingLogsOnce(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", filepath.Join(dir, "no-bin"))
	t.Setenv("TEMP", dir)
	xpropUnavailableLogged.Store(false)

	if x11ActiveFullscreen() {
		t.Fatal("missing xprop should report not fullscreen")
	}
	if x11ActiveFullscreen() {
		t.Fatal("missing xprop should report not fullscreen")
	}

	data, err := os.ReadFile(filepath.Join(dir, "dafeiyu-error.log"))
	if err != nil {
		t.Fatalf("expected one log line when xprop is missing: %v", err)
	}
	if n := strings.Count(string(data), "xprop"); n != 1 {
		t.Fatalf("xprop-missing log should appear exactly once, got %d:\n%s", n, data)
	}
}
