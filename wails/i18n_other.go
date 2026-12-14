//go:build !windows

package main

import (
	"os"
	"strings"
)

// 非 Windows：按 POSIX 区域环境变量推断界面语言，中文 / 日语之外一律用英语。
func systemUILang() string {
	for _, k := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		v := strings.ToLower(strings.TrimSpace(os.Getenv(k)))
		if v == "" {
			continue
		}
		if strings.Contains(v, "zh") {
			return "zh"
		}
		if strings.Contains(v, "ja") {
			return "ja"
		}
		return "en"
	}
	return "en"
}
