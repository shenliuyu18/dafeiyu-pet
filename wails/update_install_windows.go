//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// 下载完成后先退出桌宠，再打开交互式安装界面；安装结束（或取消）后重新启动桌宠。
func (a *App) spawnInteractiveUpdate(installer string) bool {
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	script := filepath.Join(os.TempDir(), fmt.Sprintf("dafeiyu-update-ui-%d.cmd", time.Now().UnixNano()))
	lines := []string{
		"@echo off",
		"ping -n 4 127.0.0.1 >nul",
		fmt.Sprintf(`start /wait "" "%s"`, installer),
		"ping -n 3 127.0.0.1 >nul",
		fmt.Sprintf(`start "" "%s" --restore-session`, exe),
		`del "%~f0"`,
	}
	if os.WriteFile(script, []byte(strings.Join(lines, "\r\n")+"\r\n"), 0644) != nil {
		return false
	}
	cmd := exec.Command("cmd.exe", "/c", script)
	cmd.SysProcAttr = hiddenProcAttr()
	return cmd.Start() == nil
}

func (a *App) spawnSilentUpdate(installer string) bool {
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	script := filepath.Join(os.TempDir(), fmt.Sprintf("dafeiyu-update-%d.cmd", time.Now().UnixNano()))
	lines := []string{
		"@echo off",
		"ping -n 4 127.0.0.1 >nul",
		fmt.Sprintf(`start /wait "" "%s" /S`, installer),
		"ping -n 3 127.0.0.1 >nul",
		fmt.Sprintf(`start "" "%s" --restore-session`, exe),
		`del "%~f0"`,
	}
	if os.WriteFile(script, []byte(strings.Join(lines, "\r\n")+"\r\n"), 0644) != nil {
		return false
	}
	cmd := exec.Command("cmd.exe", "/c", script)
	cmd.SysProcAttr = hiddenProcAttr()
	return cmd.Start() == nil
}

// runUpdateRelaunchHelper 仅在非 Windows 的 dmg/deb 安装后使用，Windows 由 cmd 脚本等待安装器后重启。
func runUpdateRelaunchHelper() {}
