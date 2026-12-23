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
	if list[0].key != "0" || list[0].x != 0 || list[0].w != 1920 || !list[0].main {
		t.Fatalf("first monitor wrong: %+v", list[0])
	}
	if list[1].key != "1" || list[1].x != 1920 || list[1].w != 1280 || list[1].main {
		t.Fatalf("second monitor wrong: %+v", list[1])
	}
}

func TestParseXrandrMonitorsEmpty(t *testing.T) {
	if got := parseXrandrMonitors("Monitors: 0\n"); len(got) != 0 {
		t.Fatalf("want empty, got %+v", got)
	}
}
