//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

func lowPowerSupported() bool { return true }

// RestartApp 供前端在切换低功耗模式后调用：以当前槽位重启本进程。
// 用隐藏的 cmd 脚本：先等本进程退出释放槽位互斥，再按原槽位与隔离标记拉起。
func (a *App) RestartApp() map[string]interface{} {
	a.mu.Lock()
	slot := instanceSlot
	a.mu.Unlock()
	a.saveStateNow()
	exe, err := os.Executable()
	if err != nil {
		return map[string]interface{}{"ok": false}
	}
	args := instanceLaunchArgs()
	if slot >= 1 && slot <= maxInstances {
		args = append(args, fmt.Sprintf("--slot=%d", slot))
	}
	script := filepath.Join(os.TempDir(), "dafeiyu-restart-"+strconv.Itoa(slot)+".cmd")
	lines := "@echo off\r\nping -n 3 127.0.0.1 >nul\r\nstart \"\" \"" + exe + "\" " + strings.Join(args, " ") + "\r\ndel \"%~f0\"\r\n"
	if err := os.WriteFile(script, []byte(lines), 0644); err != nil {
		return map[string]interface{}{"ok": false}
	}
	cmd := exec.Command("cmd.exe", "/c", script)
	cmd.SysProcAttr = hiddenProcAttr()
	if err := cmd.Start(); err != nil {
		return map[string]interface{}{"ok": false}
	}
	go func() { a.Quit() }()
	return map[string]interface{}{"ok": true, "restarting": true}
}
