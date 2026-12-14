//go:build windows

package main

import "golang.org/x/sys/windows"

var procGetUserDefaultUILanguage = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetUserDefaultUILanguage")

// 系统 UI 语言：中文 / 日语之外的区域一律用英语。
func systemUILang() string {
	r, _, _ := procGetUserDefaultUILanguage.Call()
	return langFromLANGID(uint32(r))
}
