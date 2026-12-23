//go:build linux && !windows

package main

// Linux 高 DPI：GTK3 使用整数缩放（GDK_SCALE，或 GNOME 的 scaling-factor），
// xrandr 给的是物理像素，而 Wails 的 gtk_window_resize/gtk_window_move 与前端 CSS
// 使用 GTK 逻辑像素。这里统一把显示器几何换算成逻辑坐标，XShape / XQueryPointer
// 则按同一倍率换算回物理像素，避免高缩放屏下窗口铺得过大、命中区与鼠标错位。

import (
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
)

var (
	linuxScaleOnce  sync.Once
	linuxScaleValue float64
)

func parseGDKScale(v string) (float64, bool) {
	v = strings.TrimSpace(v)
	if v == "" {
		return 0, false
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil || f < 1 || f > 4 {
		return 0, false
	}
	return f, true
}

func parseGsettingsScaling(v string) (float64, bool) {
	fields := strings.Fields(strings.TrimSpace(v))
	for i := len(fields) - 1; i >= 0; i-- {
		n, err := strconv.Atoi(fields[i])
		if err == nil {
			if n >= 1 && n <= 4 {
				return float64(n), true
			}
			return 0, false
		}
	}
	return 0, false
}

func detectLinuxDisplayScale() float64 {
	if s, ok := parseGDKScale(os.Getenv("GDK_SCALE")); ok {
		return s
	}
	if out, err := exec.Command("gsettings", "get", "org.gnome.desktop.interface", "scaling-factor").Output(); err == nil {
		if s, ok := parseGsettingsScaling(string(out)); ok {
			return s
		}
	}
	return 1
}

func linuxDisplayScale() float64 {
	linuxScaleOnce.Do(func() {
		linuxScaleValue = detectLinuxDisplayScale()
		if linuxScaleValue != 1 {
			crashLog("scale", "linux display scale="+strconv.FormatFloat(linuxScaleValue, 'f', -1, 64))
		}
	})
	if linuxScaleValue <= 0 {
		return 1
	}
	return linuxScaleValue
}

func platformDisplayScale() float64 { return linuxDisplayScale() }
