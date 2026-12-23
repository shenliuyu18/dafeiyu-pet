//go:build linux && !windows

package main

import (
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

// xrandr --listmonitors / --listactivemonitors 每行形如：
//
//	0: +*DP-1 1920/500x1080/300+0+0  DP-1
//	1: +HDMI-1 1280/300x720/200+-1280+0  HDMI-1
//
// 字段含义：序号: [自动标记+][主屏标记*]<显示器名> <宽>/<mm宽>x<高>/<mm高>+<x>+<y> <输出名...>
// xrandr 用 "%d+%d+%d" 打印坐标，负偏移会变成 "+-1280"。
var xrandrMonitorRe = regexp.MustCompile(`(?m)^\s*(\d+):\s+([+*]*)(\S+)\s+(\d+)/\d+x(\d+)/\d+\+(-?\d+)\+(-?\d+)`)

// platformMonitorGeom 用 xrandr 解析各显示器几何，供多屏选择使用。
func platformMonitorGeom() []monitorGeom {
	// --listactivemonitors 只返回当前启用的显示器；旧版 xrandr 不支持时退回 --listmonitors。
	if out, err := exec.Command("xrandr", "--listactivemonitors").Output(); err == nil {
		if list := parseXrandrMonitors(string(out)); len(list) > 0 {
			return list
		}
	}
	out, err := exec.Command("xrandr", "--listmonitors").Output()
	if err != nil {
		return nil
	}
	return parseXrandrMonitors(string(out))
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
