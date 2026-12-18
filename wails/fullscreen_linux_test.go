//go:build linux && !windows

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLinuxFullscreenTickManualHiddenNotResurrected(t *testing.T) {
	a := &App{}
	a.hidden = true // 用户手动隐藏

	a.linuxFullscreenTick(true, true)
	if a.fsHidden {
		t.Fatal("manual hidden must not set fsHidden")
	}
	if !a.hidden {
		t.Fatal("manual hidden flag must stay")
	}

	a.linuxFullscreenTick(true, false)
	if !a.hidden || a.shown {
		t.Fatal("manual hidden must stay hidden after fullscreen ends")
	}
}

func TestLinuxFullscreenTickHidesAndRestores(t *testing.T) {
	a := &App{state: map[string]interface{}{"fullscreenHide": true}}

	a.linuxFullscreenTick(true, true)
	if !a.fsHidden {
		t.Fatal("fullscreen should mark fsHidden")
	}
	if a.hidden {
		t.Fatal("fullscreen hide must not set manual hidden flag")
	}
	if a.shown {
		t.Fatal("window must stay hidden while fullscreen")
	}

	a.linuxFullscreenTick(true, false)
	if a.fsHidden {
		t.Fatal("leaving fullscreen should clear fsHidden")
	}
	if !a.shown || a.hidden {
		t.Fatal("leaving fullscreen should show window when not manually hidden")
	}
}

func TestLinuxFullscreenTickDisabledClearsHidden(t *testing.T) {
	a := &App{state: map[string]interface{}{"fullscreenHide": false}}
	a.fsHidden = true

	a.linuxFullscreenTick(false, false)
	if a.fsHidden {
		t.Fatal("disabling fullscreenHide must clear fsHidden")
	}
	if !a.shown {
		t.Fatal("disabling fullscreenHide should restore window")
	}
}

func TestLinuxFullscreenTickManualHideDuringFullscreenStaysHidden(t *testing.T) {
	a := &App{state: map[string]interface{}{"fullscreenHide": true}}
	a.linuxFullscreenTick(true, true)
	if !a.fsHidden {
		t.Fatal("fullscreen should mark fsHidden")
	}
	a.hidden = true // 全屏隐藏期间用户手动隐藏

	a.linuxFullscreenTick(true, false)
	if a.fsHidden {
		t.Fatal("leaving fullscreen should clear fsHidden")
	}
	if a.shown {
		t.Fatal("manually hidden pet must not be shown on fullscreen exit")
	}
}

func TestLinuxFullscreenTickBusySkipsHide(t *testing.T) {
	a := &App{panelOpen: true}
	a.linuxFullscreenTick(true, true)
	if a.fsHidden {
		t.Fatal("busy (panel open) must not hide for fullscreen")
	}
}

func TestLinuxFullscreenDiagnosticsReportsRealState(t *testing.T) {
	a := &App{state: map[string]interface{}{"fullscreenHide": true}}
	a.linuxFullscreenTick(true, true)

	d := a.FullscreenDiagnostics()
	if d["enabled"] != true || d["active"] != true || d["fsHidden"] != true {
		t.Fatalf("diagnostics should reflect real state, got %+v", d)
	}
	if d["signal"] != "x11-ewmh" {
		t.Fatalf("signal should name x11 probe, got %v", d["signal"])
	}
	if _, ok := d["entries"].([]map[string]interface{}); !ok {
		t.Fatalf("entries should be an array, got %T", d["entries"])
	}

	a.state["fullscreenHide"] = false
	a.linuxFullscreenTick(false, false)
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
