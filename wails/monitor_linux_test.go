//go:build linux && !windows

package main

import "testing"

func TestParseXrandrMonitors(t *testing.T) {
	out := `Monitors: 2
 0: +DP-1 1920/500x1080/300+0+0  DP-1
 1: +HDMI-1 1280/300x720/200+1920+0  HDMI-1
`
	list := parseXrandrMonitors(out)
	if len(list) != 2 {
		t.Fatalf("got %d monitors, want 2: %+v", len(list), list)
	}
	if list[0].key != "DP-1" || list[0].legacy != "0" || list[0].x != 0 || list[0].w != 1920 || !list[0].main {
		t.Fatalf("first monitor wrong: %+v", list[0])
	}
	if list[1].key != "HDMI-1" || list[1].legacy != "1" || list[1].x != 1920 || list[1].w != 1280 || list[1].main {
		t.Fatalf("second monitor wrong: %+v", list[1])
	}
}

func TestParseXrandrMonitorsPrimaryStarAndNegativeOffset(t *testing.T) {
	// xrandr 用 * 标记主屏，负偏移打印为 "+-1280"。
	out := `Monitors: 2
 0: +HDMI-1 1920/500x1080/300+0+0  HDMI-1
 1: +*DP-1 1920/500x1080/300+-1920+0  DP-1
`
	list := parseXrandrMonitors(out)
	if len(list) != 2 {
		t.Fatalf("got %d monitors, want 2: %+v", len(list), list)
	}
	if list[0].main {
		t.Fatalf("first monitor should not be main: %+v", list[0])
	}
	if !list[1].main || list[1].x != -1920 || list[1].y != 0 || list[1].key != "DP-1" {
		t.Fatalf("primary negative-offset monitor wrong: %+v", list[1])
	}
	// 相同几何、不同设备名的两块屏，key 必须不同。
	if list[0].key == list[1].key {
		t.Fatalf("monitor keys should differ")
	}
}

func TestParseXrandrMonitorsNoMainMarkerFallsBackToFirst(t *testing.T) {
	out := `Monitors: 2
 0: +eDP-1 1920/300x1080/170+0+0  eDP-1
 1: +HDMI-1 1280/300x720/200+1920+0  HDMI-1
`
	list := parseXrandrMonitors(out)
	if len(list) != 2 || !list[0].main || list[1].main {
		t.Fatalf("first monitor should be fallback main: %+v", list)
	}
}

func TestParseXrandrMonitorsEmpty(t *testing.T) {
	if got := parseXrandrMonitors("Monitors: 0\n"); len(got) != 0 {
		t.Fatalf("want empty, got %+v", got)
	}
}

func TestLegacySeqKeyMatchesNewDeviceKey(t *testing.T) {
	geos := []monitorGeom{
		{key: "DP-1", legacy: "0", x: 0, y: 0, w: 1920, h: 1080, main: true},
		{key: "HDMI-1", legacy: "1", x: 1920, y: 0, w: 1280, h: 720},
	}
	if g, ok := chooseMonitorGeom(geos, "1"); !ok || g.key != "HDMI-1" {
		t.Fatalf("legacy seq key should resolve to HDMI-1, got %+v ok=%v", g, ok)
	}
	if got := normalizeMonitorSelection(geos, "1"); got != "HDMI-1" {
		t.Fatalf("normalize legacy = %q, want HDMI-1", got)
	}
	if got := normalizeMonitorSelection(geos, "0"); got != "" {
		t.Fatalf("main selection should normalize to empty, got %q", got)
	}
	if got := normalizeMonitorSelection(geos, "gone"); got != "" {
		t.Fatalf("missing selection should normalize to empty, got %q", got)
	}
}
