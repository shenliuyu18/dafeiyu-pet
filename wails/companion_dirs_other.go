//go:build !windows

package main

// 非 Windows 暂无稳定的目录创建时间接口，返回空让调用方回退到今天。
func dirCreationDay(dir string) string { return "" }
