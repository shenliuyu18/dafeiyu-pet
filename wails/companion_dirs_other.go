//go:build !windows

package main

// 目录“创建日期”用于 1.5.6 的相遇日回填：
//   - macOS：stat -f %B（Birth time）
//   - Linux：stat -c %W（birth），文件系统不支持时退到 %Z（change time）
// 都取不到时返回空，调用方会回退到今天。

import (
	"os/exec"
	goruntime "runtime"
	"strconv"
	"strings"
	"time"
)

func dirCreationDay(dir string) string {
	if sec := statEpoch(dir, "-f", "%B"); sec > 0 {
		return time.Unix(sec, 0).Format("2006-01-02")
	}
	if goruntime.GOOS != "darwin" {
		if sec := statEpoch(dir, "-c", "%Z"); sec > 0 {
			return time.Unix(sec, 0).Format("2006-01-02")
		}
	}
	return ""
}

func statEpoch(dir, flag, format string) int64 {
	out, err := exec.Command("stat", flag, format, dir).Output()
	if err != nil {
		return 0
	}
	n, err := strconv.ParseInt(strings.TrimSpace(string(out)), 10, 64)
	if err != nil || n <= 0 {
		return 0
	}
	return n
}
