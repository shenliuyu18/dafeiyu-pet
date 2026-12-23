//go:build !windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"strings"
)

// 非 Windows：允许绝对路径的应用程序——macOS 的 .app 包（目录）、可执行文件、
// .desktop 启动器或普通文件（交给系统默认程序打开）。
func launchAppValueOK(p string) bool {
	if p == "" {
		return true
	}
	if len(p) > 1024 || strings.ContainsRune(p, 0) || !strings.HasPrefix(p, "/") {
		return false
	}
	for _, seg := range strings.Split(p, "/") {
		if seg == ".." {
			return false
		}
	}
	return true
}

func launchAppTargetOK(p string, st os.FileInfo) bool {
	if st.Mode().IsRegular() {
		return true
	}
	return goruntime.GOOS == "darwin" && st.IsDir() && strings.HasSuffix(strings.ToLower(p), ".app")
}

func launchAppPath(p string) error {
	if goruntime.GOOS == "darwin" {
		return exec.Command("open", p).Start()
	}
	// Linux：.desktop 优先用 GIO / gtk-launch 走桌面启动器，失败再退回 xdg-open。
	if strings.HasSuffix(strings.ToLower(p), ".desktop") {
		if err := exec.Command("gio", "launch", p).Start(); err == nil {
			return nil
		}
		base := strings.TrimSuffix(filepath.Base(p), ".desktop")
		if err := exec.Command("gtk-launch", base).Start(); err == nil {
			return nil
		}
		return startDetached("xdg-open", p)
	}
	// 可执行文件直接启动（不经 shell，路径参数原样传递）；其余交给 xdg-open。
	if st, err := os.Stat(p); err == nil && st.Mode().IsRegular() && st.Mode()&0o111 != 0 {
		cmd := exec.Command(p)
		cmd.Dir = filepath.Dir(p)
		cmd.SysProcAttr = detachProcAttr()
		if err := cmd.Start(); err == nil {
			_ = cmd.Process.Release()
			return nil
		}
	}
	return startDetached("xdg-open", p)
}

func startDetached(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.SysProcAttr = detachProcAttr()
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	_ = cmd.Process.Release()
	return nil
}

func (a *App) pickAppFilterLabel() string {
	return a.t("应用程序 / 可执行文件", "Applications / executables", "アプリ / 実行ファイル")
}
