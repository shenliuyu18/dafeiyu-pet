//go:build darwin && !windows

package main

import "os/exec"

// macOS 从 Finder 启动时通常没有 LANG/LC_ALL，必须读系统偏好 AppleLanguages；
// 读不到时再退回 POSIX 环境变量，最后默认英文。
func systemUILang() string {
	if out, err := exec.Command("defaults", "read", "-g", "AppleLanguages").Output(); err == nil {
		if l := langFromAppleLanguages(string(out)); l != "" {
			return l
		}
	}
	if l := langFromLocaleEnv(); l != "" {
		return l
	}
	return "en"
}
