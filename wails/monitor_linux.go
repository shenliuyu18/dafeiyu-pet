//go:build linux && !windows

package main

import (
	"fmt"
	"math"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
)

// xrandr --listmonitors / --listactivemonitors 每行形如：
//
//	0: +*DP-1 1920/500x1080/300+0+0  DP-1
//	1: +HDMI-1 1280/300x720/200+-1280+0  HDMI-1
//
// 字段含义：序号: [自动标记+][主屏标记*]<显示器名> <宽>/<mm宽>x<高>/<mm高>+<x>+<y> <输出名...>
// xrandr 用 "%d+%d+%d" 打印坐标，负偏移会变成 "+-1280"。
var xrandrMonitorRe = regexp.MustCompile(`(?m)^\s*(\d+):\s+([+*]*)(\S+)\s+(\d+)/\d+x(\d+)/\d+\+(-?\d+)\+(-?\d+)`)

var xrandrMissingLogged atomic.Bool

// platformMonitorGeom 用 xrandr 解析各显示器几何，扣除桌面面板（EWMH struts）得到
// 每块屏的工作区，再按 GTK 逻辑缩放换算坐标（与 Wails 窗口 API / 前端 CSS 一致）。
func platformMonitorGeom() []monitorGeom {
	var raw []byte
	// --listactivemonitors 只返回当前启用的显示器；旧版 xrandr 不支持时退回 --listmonitors。
	if out, err := exec.Command("xrandr", "--listactivemonitors").Output(); err == nil {
		raw = out
	}
	if len(parseXrandrMonitors(string(raw))) == 0 {
		out, err := exec.Command("xrandr", "--listmonitors").Output()
		if err != nil {
			if xrandrMissingLogged.CompareAndSwap(false, true) {
				crashLog("monitor", "xrandr 不可用（需安装 x11-xserver-utils），多屏选择退回到窗口系统默认屏幕")
			}
			return nil
		}
		raw = out
	}
	list := parseXrandrMonitors(string(raw))
	if len(list) == 0 {
		return nil
	}
	if struts, sw, sh := x11Struts(); len(struts) > 0 {
		for i := range list {
			list[i] = subtractStruts(list[i], struts, sw, sh)
		}
	}
	return scaleMonitorGeoms(list, linuxDisplayScale())
}

// parseXrandrMonitors 解析 xrandr 的显示器列表。
// key 用显示器名（输出名），不用序号：序号在插拔/重启后可能指向另一块屏；
// legacy 保留旧版本保存的序号 key，仅用于升级后的一次性兼容匹配。
func parseXrandrMonitors(out string) []monitorGeom {
	var list []monitorGeom
	seen := map[string]int{}
	hasMain := false
	for _, m := range xrandrMonitorRe.FindAllStringSubmatch(out, -1) {
		w, _ := strconv.Atoi(m[4])
		h, _ := strconv.Atoi(m[5])
		x, _ := strconv.Atoi(m[6])
		y, _ := strconv.Atoi(m[7])
		name := m[3]
		key := name
		seen[key]++
		if seen[key] > 1 {
			// 极端情况下同名显示器（如自定义 monitor 名冲突），追加序号保证 key 唯一。
			key = fmt.Sprintf("%s#%d", name, seen[key])
		}
		main := strings.Contains(m[2], "*")
		if main {
			hasMain = true
		}
		list = append(list, monitorGeom{
			key: key, legacy: m[1], label: name,
			x: x, y: y, w: w, h: h,
			main: main,
		})
	}
	// 某些驱动没有标记主屏：沿用第一块作为主屏，保证界面始终有“主屏”可选。
	if !hasMain && len(list) > 0 {
		list[0].main = true
	}
	return list
}

// scaleMonitorGeoms 把 xrandr 的物理像素几何换算成 GTK 逻辑坐标（除以缩放倍率）。
// label 保留原始分辨率便于用户辨认；key/legacy 不变。
func scaleMonitorGeoms(list []monitorGeom, scale float64) []monitorGeom {
	if scale <= 0 {
		scale = 1
	}
	out := make([]monitorGeom, len(list))
	for i, g := range list {
		if scale != 1 {
			g.x = int(math.Round(float64(g.x) / scale))
			g.y = int(math.Round(float64(g.y) / scale))
			g.w = int(math.Round(float64(g.w) / scale))
			g.h = int(math.Round(float64(g.h) / scale))
		}
		out[i] = g
	}
	return out
}

// ---------------- 工作区（扣除 EWMH 面板 struts） ----------------

type strutRect struct{ x, y, w, h int }

// strutRectsFromPartial 把 _NET_WM_STRUT_PARTIAL 的 12 个字段换算成面板占据的矩形。
// 字段顺序：left, right, top, bottom, left_start_y, left_end_y, right_start_y,
// right_end_y, top_start_x, top_end_x, bottom_start_x, bottom_end_x。
// start/end 为 0 时按整条边处理（部分 WM 不填范围）。
func strutRectsFromPartial(vals [12]int, screenW, screenH int) []strutRect {
	left, right, top, bottom := vals[0], vals[1], vals[2], vals[3]
	var out []strutRect
	add := func(x, y, w, h int) {
		if w > 0 && h > 0 {
			out = append(out, strutRect{x: x, y: y, w: w, h: h})
		}
	}
	if left > 0 {
		y0, y1 := vals[4], vals[5]
		if vals[5] <= vals[4] {
			y0, y1 = 0, screenH
		}
		add(0, y0, left, y1-y0)
	}
	if right > 0 {
		y0, y1 := vals[6], vals[7]
		if vals[7] <= vals[6] {
			y0, y1 = 0, screenH
		}
		add(screenW-right, y0, right, y1-y0)
	}
	if top > 0 {
		x0, x1 := vals[8], vals[9]
		if vals[9] <= vals[8] {
			x0, x1 = 0, screenW
		}
		add(x0, 0, x1-x0, top)
	}
	if bottom > 0 {
		x0, x1 := vals[10], vals[11]
		if vals[11] <= vals[10] {
			x0, x1 = 0, screenW
		}
		add(x0, screenH-bottom, x1-x0, bottom)
	}
	return out
}

// subtractStruts 从显示器工作区里扣除与某块屏重叠的面板（任务栏 / Dock / 顶栏）。
// 只处理沿屏幕边缘、覆盖该屏大部分宽度或高度的面板；居中浮层不收缩工作区。
func subtractStruts(mon monitorGeom, struts []strutRect, screenW, screenH int) monitorGeom {
	for _, p := range struts {
		mon = subtractPanelRect(mon, p)
	}
	return mon
}

func subtractPanelRect(mon monitorGeom, p strutRect) monitorGeom {
	mx0, my0 := mon.x, mon.y
	mx1, my1 := mon.x+mon.w, mon.y+mon.h
	px0, py0 := p.x, p.y
	px1, py1 := p.x+p.w, p.y+p.h
	if px1 <= mx0 || px0 >= mx1 || py1 <= my0 || py0 >= my1 {
		return mon
	}
	overlapW := minInt(px1, mx1) - maxInt(px0, mx0)
	overlapH := minInt(py1, my1) - maxInt(py0, my0)
	switch {
	case py0 <= my0 && py1 < my1 && overlapW*3 >= (mx1-mx0)*2:
		my0 = maxInt(my0, py1)
	case py1 >= my1 && py0 > my0 && overlapW*3 >= (mx1-mx0)*2:
		my1 = minInt(my1, py0)
	case px0 <= mx0 && px1 < mx1 && overlapH*3 >= (my1-my0)*2:
		mx0 = maxInt(mx0, px1)
	case px1 >= mx1 && px0 > mx0 && overlapH*3 >= (my1-my0)*2:
		mx1 = minInt(mx1, px0)
	default:
		return mon
	}
	if mx1-mx0 < 100 || my1-my0 < 100 {
		return mon
	}
	mon.x, mon.y = mx0, my0
	mon.w, mon.h = mx1-mx0, my1-my0
	return mon
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
