//go:build !windows

package main

import (
	"fmt"
	"os/exec"
	goruntime "runtime"
)

// Linux 用 WebViewGpuPolicyNever 支持低功耗；macOS 使用 WKWebView，没有公开的
// 关闭 GPU 合成接口，由前端隐藏该开关（改用省电模式）。
func lowPowerSupported() bool { return goruntime.GOOS == "linux" }

// RestartApp 供前端在切换低功耗模式后调用：以当前槽位重启本进程。
// 复用休眠唤醒的 --resume-restart-helper：它在独立进程里等旧实例退出后再按原槽位
// 拉起自身，避免在旧进程里等槽位锁释放。AppImage 下 selfLaunchPath 返回原始路径。
func (a *App) RestartApp() map[string]interface{} {
	a.mu.Lock()
	slot := instanceSlot
	a.mu.Unlock()
	a.saveStateNow()
	exe := selfLaunchPath()
	if exe == "" {
		return map[string]interface{}{"ok": false}
	}
	args := instanceLaunchArgs("--restart-helper")
	if slot >= 1 && slot <= maxInstances {
		args = append(args, fmt.Sprintf("--slot=%d", slot))
	}
	cmd := exec.Command(exe, args...)
	cmd.SysProcAttr = detachProcAttr()
	if err := cmd.Start(); err != nil {
		crashLog("restart", "启动重启器失败: "+err.Error())
		return map[string]interface{}{"ok": false}
	}
	_ = cmd.Process.Release()
	go func() { a.Quit() }()
	return map[string]interface{}{"ok": true, "restarting": true}
}
