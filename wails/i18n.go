package main

// 原生界面的语言（托盘、文件选择框、气泡通知）。前端语言保存在 state.lang，
// 这里用原子值缓存，避免托盘绘制时与状态锁互相等待。

import (
	"os"
	"strings"
	"sync/atomic"
)

var uiLangStore atomic.Value

// langFromLANGID 把 Windows LANGID 映射为界面语言；纯函数，跨平台保留供单测使用。
func langFromLANGID(id uint32) string {
	switch id & 0x3ff {
	case 0x04:
		return "zh"
	case 0x11:
		return "ja"
	}
	return "en"
}

func init() { uiLangStore.Store(systemUILang()) }

func normalizeLang(v string) string {
	switch v {
	case "en", "ja":
		return v
	}
	return "zh"
}

func (a *App) setUILang(v string) { uiLangStore.Store(normalizeLang(v)) }

func (a *App) uiLang() string {
	if v, ok := uiLangStore.Load().(string); ok {
		return normalizeLang(v)
	}
	return "zh"
}

func (a *App) displayName() string {
	return a.t("大肥鱼桌宠", "Big Fat Fish Desktop Pet", "大肥魚デスクトップペット")
}

func (a *App) t(zh, en, ja string) string { return t3(zh, en, ja) }

// t3 是给没有 App 接收者的函数（账本 fetch、更新错误）用的三语助手。
func t3(zh, en, ja string) string {
	switch uiLang() {
	case "en":
		return en
	case "ja":
		return ja
	}
	return zh
}

func uiLang() string {
	if v, ok := uiLangStore.Load().(string); ok {
		return normalizeLang(v)
	}
	return "zh"
}

// langOfLocaleTag 把 zh-Hans-CN / ja-JP / en-US 等标签归一化为 zh / ja / en。
func langOfLocaleTag(tag string) string {
	t := strings.ToLower(strings.TrimSpace(tag))
	switch {
	case strings.HasPrefix(t, "zh"):
		return "zh"
	case strings.HasPrefix(t, "ja"):
		return "ja"
	default:
		return "en"
	}
}

// langFromLocaleEnv 按 POSIX 区域环境变量推断界面语言；没有任何变量时返回 ""。
func langFromLocaleEnv() string {
	for _, k := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		v := strings.TrimSpace(os.Getenv(k))
		if v == "" {
			continue
		}
		// 只识别明确的 zh/ja，其他地区（fr/de/C/POSIX）按英文处理。
		if i := strings.IndexAny(v, "._@"); i >= 0 {
			v = v[:i]
		}
		return langOfLocaleTag(v)
	}
	return ""
}

// langFromAppleLanguages 解析 `defaults read -g AppleLanguages` 的输出，例如：
//
//	(
//	    "zh-Hans-CN",
//	    "en-US"
//	)
//
// 取第一项语言；解析不到返回 ""。
func langFromAppleLanguages(out string) string {
	first := out
	if i := strings.IndexByte(out, '"'); i >= 0 {
		rest := out[i+1:]
		if j := strings.IndexByte(rest, '"'); j >= 0 {
			first = rest[:j]
		} else {
			return ""
		}
	} else {
		// 无引号时取第一个非 "(" 的 token
		for _, line := range strings.Split(out, "\n") {
			t := strings.TrimSpace(line)
			t = strings.Trim(t, "(),;")
			if t != "" && t != "(" && t != ")" {
				first = t
				break
			}
		}
	}
	first = strings.TrimSpace(first)
	if first == "" || first == "(" || first == ")" {
		return ""
	}
	return langOfLocaleTag(first)
}
