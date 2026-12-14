//go:build !windows

package main

// 非 Windows 先用进程内无操作锁占位；后续可换成基于文件锁 / flock 的跨进程锁。
func lockNamed(name string) func() { return func() {} }
