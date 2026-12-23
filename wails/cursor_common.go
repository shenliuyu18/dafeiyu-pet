package main

// cursorOver 与 Windows cursorLoop 的命中判定保持一致：先看角色命中盒（容差 6px），
// 未上报时用默认角色范围（76..224 × 144..312，按 petScale 缩放）；再看气泡等软区域（容差 4px）。
// 抽成纯函数供 macOS / Linux 的鼠标跟随与悬停唤醒复用。
func cursorOver(hit RegionBox, boxes []RegionBox, px, py, ps float64, init bool, cx, cy float64) bool {
	if !init {
		return false
	}
	if ps <= 0 {
		ps = 1
	}
	over := false
	if hit.W > 0 && hit.H > 0 {
		over = cx >= hit.X-6 && cx <= hit.X+hit.W+6 && cy >= hit.Y-6 && cy <= hit.Y+hit.H+6
	} else {
		over = cx >= px+76*ps-6 && cx <= px+224*ps+6 && cy >= py+144*ps-6 && cy <= py+312*ps+6
	}
	if !over {
		for _, b := range boxes {
			if !b.Soft || b.W <= 0 || b.H <= 0 {
				continue
			}
			if cx >= b.X-4 && cx <= b.X+b.W+4 && cy >= b.Y-4 && cy <= b.Y+b.H+4 {
				return true
			}
		}
	}
	return over
}
