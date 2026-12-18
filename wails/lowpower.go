package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	linuxpkg "github.com/wailsapp/wails/v2/pkg/options/linux"
)

// lowPowerActive 记录本进程是否以低功耗模式启动（由 main 在 wails.Run 前写入）。
var lowPowerActive bool

// 低功耗模式：关闭 WebView2 的 GPU 加速，改用 WARP 软件渲染。
//
// 实测（1.5.6，本机 2560×1440 / DPI 150%）：
//   - 内存基本不变（约 457 MB → 442 MB，GPU 进程降 29 MB，browser 进程涨 16 MB 相抵）；
//   - 闲置时 WebView2 的 CPU 明显下降（15 秒累计 4.08s → 1.42s）。
//
// 所以定位是「省电」而非「省内存」，文案不得宣称省内存。
// GPU 策略只能在 WebView2 环境创建前决定，设置变更后需重启进程生效。

// powerOptsAtStartup 在 wails.Run 之前读取 lowPower 设置。
// 多开时该值是共享设置，落在根 dafeiyu-state.json；实例文件里不含它。
func powerOptsAtStartup() bool {
	root := filepath.Join(configRootDir(), "dafeiyu-state.json")
	if b, err := os.ReadFile(root); err == nil {
		var st map[string]interface{}
		if json.Unmarshal(b, &st) == nil {
			return boolv(st["lowPower"], false)
		}
	}
	return false
}

// linuxWebviewGpuPolicy 让 Linux 的低功耗模式与 Windows 的 WebviewGpuIsDisabled 对齐：
// 开启时强制 WebKitGTK 关闭硬件加速（软件渲染）。
func linuxWebviewGpuPolicy() linuxpkg.WebviewGpuPolicy {
	if lowPowerActive {
		return linuxpkg.WebviewGpuPolicyNever
	}
	return linuxpkg.WebviewGpuPolicyOnDemand
}

// LowPowerMode 前端查询当前低功耗模式状态。
func (a *App) LowPowerMode() map[string]interface{} {
	return map[string]interface{}{
		"enabled": a.getBool("lowPower", false),
		// 本进程是否真以低功耗模式运行（启动时决定的标志）
		"active": lowPowerActive,
	}
}

// SetLowPower 切换低功耗模式。GPU 策略只能在启动时决定，因此写盘后需重启生效。
func (a *App) SetLowPower(on bool) map[string]interface{} {
	a.set("lowPower", on)
	a.saveState()
	needRestart := on != lowPowerActive
	return map[string]interface{}{"ok": true, "enabled": on, "restartRequired": needRestart}
}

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
