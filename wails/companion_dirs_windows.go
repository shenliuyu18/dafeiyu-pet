//go:build windows

package main

import (
	"os"
	"syscall"
	"time"
)

// dirCreationDay 返回目录的创建日期（本地时区 YYYY-MM-DD）；取不到或异常返回 ""。
// 老安装升级时用它回填真实的「第一次使用」日期，避免从升级当天重新计数。
func dirCreationDay(dir string) string {
	if dir == "" {
		return ""
	}
	info, err := os.Stat(dir)
	if err != nil {
		return ""
	}
	if data, ok := info.Sys().(*syscall.Win32FileAttributeData); ok {
		ct := time.Unix(0, data.CreationTime.Nanoseconds()).In(time.Local)
		if ct.Year() >= 2000 && !ct.After(time.Now()) {
			return ct.Format(companionDayLayout)
		}
	}
	return ""
}
