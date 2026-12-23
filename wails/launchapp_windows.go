//go:build windows

package main

import (
	"os"
	"path/filepath"
	"strings"
)

// launchAppValueOK 只允许 .exe / .lnk，拒绝 UNC、过长路径与脚本文件。
func launchAppValueOK(p string) bool {
	if p == "" {
		return true
	}
	if len(p) > 1024 || strings.HasPrefix(p, `\\`) {
		return false
	}
	ext := strings.ToLower(filepath.Ext(p))
	return ext == ".exe" || ext == ".lnk"
}

func launchAppTargetOK(p string, st os.FileInfo) bool {
	return st.Mode().IsRegular()
}

func launchAppPath(p string) error {
	// 用 ShellExecuteW 打开：按文件关联处理 .exe/.lnk，不经过 cmd 解析，
	// 路径里的空格、&、% 不会被当成命令分隔符或变量展开。
	return shellOpenPath(p)
}

func (a *App) pickAppFilterLabel() string {
	return a.t("应用 / 快捷方式", "Applications / shortcuts", "アプリ / ショートカット")
}
