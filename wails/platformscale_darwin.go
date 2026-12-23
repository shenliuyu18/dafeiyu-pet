//go:build darwin && !windows

package main

// macOS 的屏幕几何与鼠标坐标都以「点」为单位，WebView CSS 像素同样是点，无需换算。
func platformDisplayScale() float64 { return 1 }

// cursor 事件由 region_darwin.go 的 darwinPointerLoop 负责，无需额外协程。
func (a *App) startCursorEvents() {}
