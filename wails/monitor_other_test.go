//go:build !windows

package main

import "testing"

func TestChooseMonitorGeom(t *testing.T) {
	geos := []monitorGeom{
		{key: "0", x: 0, y: 0, w: 1920, h: 1080, main: true},
		{key: "1", x: 1920, y: 0, w: 1280, h: 720},
	}
	if g, ok := chooseMonitorGeom(geos, ""); !ok || g.key != "0" {
		t.Fatalf("empty key should pick main, got %+v ok=%v", g, ok)
	}
	if g, ok := chooseMonitorGeom(geos, "1"); !ok || g.key != "1" || g.x != 1920 {
		t.Fatalf("key 1 should pick second, got %+v ok=%v", g, ok)
	}
	if g, ok := chooseMonitorGeom(geos, "missing"); !ok || g.key != "0" {
		t.Fatalf("missing key should fall back to main, got %+v ok=%v", g, ok)
	}
	if _, ok := chooseMonitorGeom(nil, "1"); ok {
		t.Fatalf("nil list should report not found")
	}
}
