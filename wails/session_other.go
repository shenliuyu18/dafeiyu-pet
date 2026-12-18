//go:build !linux

package main

// 非 Linux（Windows / macOS）无 Wayland 会话检测。
func preflightSessionCheck() {}
