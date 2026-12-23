//go:build !windows && !darwin

package main

// 非 Windows / 非 macOS：按 POSIX 区域环境变量推断界面语言，中文 / 日语之外一律用英语。
func systemUILang() string {
	if l := langFromLocaleEnv(); l != "" {
		return l
	}
	return "en"
}
