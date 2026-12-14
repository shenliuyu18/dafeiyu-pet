//go:build darwin && !windows

package main

// macOS 的逐像素点击穿透通过 NSWindow 的命中测试实现，后续在 region_darwin.m 接入。
// 目前先保留同名空实现，保证行为一致（整窗可点、不影响功能）。
func (a *App) updateWindowRegion(force bool) {}
