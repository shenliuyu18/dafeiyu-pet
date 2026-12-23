//go:build !windows

package main

import "testing"

func TestChooseMonitorGeom(t *testing.T) {
	geos := []monitorGeom{
		{key: "DP-1", legacy: "0", x: 0, y: 0, w: 1920, h: 1080, main: true},
		{key: "HDMI-1", legacy: "1", x: 1920, y: 0, w: 1280, h: 720},
	}
	if g, ok := chooseMonitorGeom(geos, ""); !ok || g.key != "DP-1" {
		t.Fatalf("empty key should pick main, got %+v ok=%v", g, ok)
	}
	if g, ok := chooseMonitorGeom(geos, "HDMI-1"); !ok || g.key != "HDMI-1" || g.x != 1920 {
		t.Fatalf("key HDMI-1 should pick second, got %+v ok=%v", g, ok)
	}
	if g, ok := chooseMonitorGeom(geos, "1"); !ok || g.key != "HDMI-1" {
		t.Fatalf("legacy seq key 1 should pick second, got %+v ok=%v", g, ok)
	}
	if g, ok := chooseMonitorGeom(geos, "missing"); !ok || g.key != "DP-1" {
		t.Fatalf("missing key should fall back to main, got %+v ok=%v", g, ok)
	}
	if _, ok := chooseMonitorGeom(nil, "1"); ok {
		t.Fatalf("nil list should report not found")
	}
}

func TestSetMonitorKeyOnlyAcceptsExactOrLegacy(t *testing.T) {
	geos := []monitorGeom{
		{key: "DP-1", legacy: "0", x: 0, y: 0, w: 1920, h: 1080, main: true},
		{key: "HDMI-1", legacy: "1", x: 1920, y: 0, w: 1280, h: 720},
	}
	if _, ok := matchMonitorGeom(geos, "0"); !ok {
		t.Fatalf("legacy key should match")
	}
	if _, ok := matchMonitorGeom(geos, "DP-1"); !ok {
		t.Fatalf("device key should match")
	}
	if _, ok := matchMonitorGeom(geos, "2"); ok {
		t.Fatalf("unknown key should not match")
	}
}

func TestGeomDiffersChecksOriginAndSize(t *testing.T) {
	wa := RECT{Left: 0, Top: 0, Right: 1920, Bottom: 1080}
	// 同尺寸但副屏在左侧：原点不同也必须判定为不同，否则窗口留在旧屏坐标。
	left := monitorGeom{x: -1920, y: 0, w: 1920, h: 1080}
	if !geomDiffers(wa, left) {
		t.Fatalf("same size different origin should differ")
	}
	same := monitorGeom{x: 0, y: 0, w: 1920, h: 1080}
	if geomDiffers(wa, same) {
		t.Fatalf("identical geometry should not differ")
	}
	taller := monitorGeom{x: 0, y: 0, w: 1920, h: 1200}
	if !geomDiffers(wa, taller) {
		t.Fatalf("size change should differ")
	}
}
