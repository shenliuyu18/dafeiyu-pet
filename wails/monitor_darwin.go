//go:build darwin && !windows

package main

/*
#cgo LDFLAGS: -framework Cocoa
#include "monitor_darwin.h"
*/
import "C"

import "fmt"

// platformMonitorGeom 通过 NSScreen 读取各显示器几何（逻辑坐标，左上角原点）。
func platformMonitorGeom() []monitorGeom {
	var buf [16]C.dafeiyu_screen_geom
	n := int(C.dafeiyu_darwin_screen_geoms(&buf[0], C.int(len(buf))))
	if n <= 0 {
		return nil
	}
	list := make([]monitorGeom, 0, n)
	seen := make(map[string]int, n)
	for i := 0; i < n; i++ {
		g := buf[i]
		key := fmt.Sprintf("m%d_%d", int(g.x), int(g.y))
		seen[key]++
		if seen[key] > 1 {
			// 镜像显示时两块屏几何可能完全相同，追加序号保证 key 唯一。
			key = fmt.Sprintf("%s_%d", key, seen[key])
		}
		list = append(list, monitorGeom{
			key:   key,
			label: fmt.Sprintf("%dx%d", int(g.w), int(g.h)),
			x:     int(g.x), y: int(g.y), w: int(g.w), h: int(g.h),
			main: g.main == 1,
		})
	}
	return list
}
