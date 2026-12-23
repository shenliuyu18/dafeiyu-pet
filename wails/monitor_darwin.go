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
	for i := 0; i < n; i++ {
		g := buf[i]
		list = append(list, monitorGeom{
			key:   fmt.Sprintf("m%d_%d", int(g.x), int(g.y)),
			label: fmt.Sprintf("%dx%d", int(g.w), int(g.h)),
			x:     int(g.x), y: int(g.y), w: int(g.w), h: int(g.h),
			main: g.main == 1,
		})
	}
	return list
}

var _ = unsafe.Pointer(nil)
