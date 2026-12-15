//go:build linux && !windows

package main

// Linux 的 StatusNotifierItem 后端是纯 Go，不依赖 GTK 主循环，直接起 goroutine 即可。
func trayStartOnMain(start func()) { go start() }
