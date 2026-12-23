//go:build linux && !windows

package main

import (
	"os/exec"
	"regexp"
	"strconv"
)

// platformMonitorGeom 用 xrandr 解析各显示器几何，供多屏选择使用。
func platformMonitorGeom() []monitorGeom {
	out, err := exec.Command("xrandr", "--listmonitors").Output()
	if err != nil {
		return nil
	}
	return parseXrandrMonitors(string(out))
}

// parseXrandrMonitors 解析 `xrandr --listmonitors` 输出。
// 形如： 0: +rdp-0 2560/677x1600/423+0+0  rdp-0
func parseXrandrMonitors(out string) []monitorGeom {
	re := regexp.MustCompile(`(?m)^\s*(\d+):\s+\+?([^\s]+)\s+(\d+)/\d+x(\d+)/\d+\+(\d+)\+(\d+)`)
	var list []monitorGeom
	for _, m := range re.FindAllStringSubmatch(out, -1) {
		w, _ := strconv.Atoi(m[3])
		h, _ := strconv.Atoi(m[4])
		x, _ := strconv.Atoi(m[5])
		y, _ := strconv.Atoi(m[6])
		list = append(list, monitorGeom{
			key: m[1], label: m[2], x: x, y: y, w: w, h: h,
			main: len(list) == 0,
		})
	}
	return list
}
