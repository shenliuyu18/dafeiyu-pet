//go:build windows

package main

import "testing"

func TestMonikerOfStableAndPrimary(t *testing.T) {
	primary := monitorInfo{DwFlags: monitorinfofPrimary, RcWork: RECT{Left: 0, Top: 0, Right: 1920, Bottom: 1040}}
	if got := monikerOf(primary, 0); got != "primary" {
		t.Fatalf("primary moniker = %q", got)
	}
	secondary := monitorInfo{RcWork: RECT{Left: 1920, Top: 0, Right: 3840, Bottom: 1040}}
	if got := monikerOf(secondary, 1); got != "m1920_0" {
		t.Fatalf("secondary moniker = %q", got)
	}
	// 负坐标（主屏左侧的副屏）也要能稳定区分
	left := monitorInfo{RcWork: RECT{Left: -1280, Top: -200, Right: 0, Bottom: 800}}
	if got := monikerOf(left, 2); got != "m-1280_-200" {
		t.Fatalf("left moniker = %q", got)
	}
}

func TestItoa(t *testing.T) {
	cases := map[int]string{0: "0", 7: "7", -5: "-5", 1920: "1920", -1280: "-1280"}
	for in, want := range cases {
		if got := itoa(in); got != want {
			t.Fatalf("itoa(%d) = %q, want %q", in, got, want)
		}
	}
}

func TestSelectedWorkAreaFallsBackToPrimaryWhenUnknown(t *testing.T) {
	prevIso := isolatedMode
	isolatedMode = true
	t.Cleanup(func() { isolatedMode = prevIso })
	t.Setenv("APPDATA", t.TempDir())

	a := &App{state: map[string]interface{}{"monitor": "does-not-exist"}}
	wa := a.selectedWorkArea()
	if wa.Right <= wa.Left || wa.Bottom <= wa.Top {
		t.Fatalf("fallback work area invalid: %+v", wa)
	}
}

func TestMonitorListForUIAlwaysHasSelection(t *testing.T) {
	prev := isolatedMode
	isolatedMode = true
	t.Cleanup(func() { isolatedMode = prev })

	a := &App{state: map[string]interface{}{}}
	list := a.monitorListForUI()
	if len(list) == 0 {
		t.Fatalf("monitor list is empty")
	}
	found := false
	for _, m := range list {
		if cur, _ := m["current"].(bool); cur {
			found = true
		}
	}
	if !found {
		t.Fatalf("no current monitor in %+v", list)
	}
}

func TestMonitorListDropsMissingSelection(t *testing.T) {
	prev := isolatedMode
	isolatedMode = true
	t.Cleanup(func() { isolatedMode = prev })

	a := &App{state: map[string]interface{}{"monitor": "ghost-monitor"}}
	r := a.MonitorList()
	if sel, _ := r["selected"].(string); sel != "" {
		t.Fatalf("stale selection should be cleared, got %q", sel)
	}
	list, _ := r["monitors"].([]map[string]interface{})
	if len(list) == 0 {
		t.Fatalf("no monitors")
	}
	cur := false
	for _, m := range list {
		if v, _ := m["current"].(bool); v {
			cur = true
		}
	}
	if !cur {
		t.Fatalf("no current monitor after stale selection: %+v", list)
	}
}

func TestDeviceMonikerUnique(t *testing.T) {
	a := deviceMoniker(`\\.\DISPLAY1`)
	b := deviceMoniker(`\\.\DISPLAY39`)
	if a != "dDISPLAY1" || b != "dDISPLAY39" {
		t.Fatalf("deviceMoniker = %q, %q", a, b)
	}
	if a == b {
		t.Fatalf("device monikers should differ")
	}
	if deviceMoniker("") != "" {
		t.Fatalf("empty device should yield empty key")
	}
}

func TestClampPetToWorkAreaUsesTargetScale(t *testing.T) {
	// 3840×2160 @ 200% 的逻辑工作区是 1920×1080；宠物必须按目标屏 DPI 夹回。
	wa := RECT{Left: 0, Top: 0, Right: 3840, Bottom: 2160}
	a := &App{petX: 5000, petY: 5000, petScale: 1}
	a.clampPetToWorkAreaLocked(wa, 2.0)
	if a.petX != 1840 || a.petY != 1000 {
		t.Fatalf("clamp at 200%% = (%.0f,%.0f), want (1840,1000)", a.petX, a.petY)
	}
	a.petX, a.petY = -50, -10
	a.clampPetToWorkAreaLocked(wa, 2.0)
	if a.petX != 0 || a.petY != 0 {
		t.Fatalf("negative coords should clamp to 0, got (%.0f,%.0f)", a.petX, a.petY)
	}
}
