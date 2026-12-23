//go:build linux && !windows

package main

import "testing"

func TestScaleMonitorGeoms(t *testing.T) {
	in := []monitorGeom{
		{key: "DP-1", legacy: "0", x: 0, y: 0, w: 3840, h: 2160, main: true},
		{key: "HDMI-1", legacy: "1", x: 3840, y: 360, w: 2560, h: 1440},
	}
	out := scaleMonitorGeoms(in, 2)
	if out[0].w != 1920 || out[0].h != 1080 || out[0].x != 0 || out[0].key != "DP-1" {
		t.Fatalf("primary scaled wrong: %+v", out[0])
	}
	if out[1].x != 1920 || out[1].y != 180 || out[1].w != 1280 || out[1].h != 720 {
		t.Fatalf("secondary scaled wrong: %+v", out[1])
	}
	if in[0].w != 3840 {
		t.Fatalf("input mutated: %+v", in[0])
	}
	same := scaleMonitorGeoms(in, 1)
	if same[0].w != 3840 || same[1].x != 3840 {
		t.Fatalf("scale 1 should keep geometry: %+v", same)
	}
}

func TestStrutRectsAndSubtract(t *testing.T) {
	// 顶部 27px 面板（整宽）+ 右侧 60px 面板（覆盖全高）。
	vals := [12]int{0, 60, 27, 0, 0, 0, 0, 1080, 0, 1920, 0, 0}
	rects := strutRectsFromPartial(vals, 1920, 1080)
	if len(rects) != 2 {
		t.Fatalf("want 2 strut rects, got %d: %+v", len(rects), rects)
	}
	mon := monitorGeom{key: "DP-1", x: 0, y: 0, w: 1920, h: 1080}
	wa := subtractStruts(mon, rects, 1920, 1080)
	if wa.x != 0 || wa.y != 27 || wa.w != 1860 || wa.h != 1053 {
		t.Fatalf("work area = %+v, want x=0 y=27 w=1860 h=1053", wa)
	}
}

func TestStrutOnlyAffectsCoveredMonitor(t *testing.T) {
	// 顶栏只覆盖左屏 0..1920，右屏从 1920 开始不受影响。
	vals := [12]int{0, 0, 27, 0, 0, 0, 0, 0, 0, 1920, 0, 0}
	rects := strutRectsFromPartial(vals, 3840, 1080)
	left := monitorGeom{key: "DP-1", x: 0, y: 0, w: 1920, h: 1080}
	right := monitorGeom{key: "HDMI-1", x: 1920, y: 0, w: 1920, h: 1080}
	if got := subtractStruts(left, rects, 3840, 1080); got.y != 27 || got.h != 1053 {
		t.Fatalf("left monitor should lose top 27px: %+v", got)
	}
	if got := subtractStruts(right, rects, 3840, 1080); got.y != 0 || got.h != 1080 {
		t.Fatalf("right monitor should be unchanged: %+v", got)
	}
}

func TestSubtractStrutsIgnoresFloatingPanel(t *testing.T) {
	// 居中浮层只覆盖屏幕中间一小块，不应收缩工作区。
	floating := []strutRect{{x: 600, y: 300, w: 400, h: 300}}
	mon := monitorGeom{x: 0, y: 0, w: 1920, h: 1080}
	if got := subtractStruts(mon, floating, 1920, 1080); got != mon {
		t.Fatalf("centered panel should not shrink work area: %+v", got)
	}
}

func TestParseLinuxScale(t *testing.T) {
	if s, ok := parseGDKScale("2"); !ok || s != 2 {
		t.Fatalf("GDK_SCALE=2 -> %v,%v", s, ok)
	}
	if _, ok := parseGDKScale("abc"); ok {
		t.Fatal("invalid GDK_SCALE accepted")
	}
	if s, ok := parseGsettingsScaling("uint32 2\n"); !ok || s != 2 {
		t.Fatalf("gsettings 2 -> %v,%v", s, ok)
	}
	if s, ok := parseGsettingsScaling("uint32 1\n"); !ok || s != 1 {
		t.Fatalf("gsettings 1 -> %v,%v", s, ok)
	}
}
