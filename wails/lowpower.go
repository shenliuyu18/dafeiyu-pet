package main

import (
	"encoding/json"
	"os"
	"path/filepath"

	linuxpkg "github.com/wailsapp/wails/v2/pkg/options/linux"
)

// lowPowerActive 记录本进程是否以低功耗模式启动（由 main 在 wails.Run 前写入）。
var lowPowerActive bool

// 低功耗模式：关闭 WebView 的硬件加速，改用软件渲染。
//
// Windows 实测（1.5.6，本机 2560×1440 / DPI 150%）：
//   - 内存基本不变（约 457 MB → 442 MB，GPU 进程降 29 MB，browser 进程涨 16 MB 相抵）；
//   - 闲置时 WebView2 的 CPU 明显下降（15 秒累计 4.08s → 1.42s）。
//
// 所以定位是「省电」而非「省内存」，文案不得宣称省内存。
// GPU 策略只能在 WebView 环境创建前决定，设置变更后需重启进程生效。
// Linux 映射为 WebKitGTK 的 WebviewGpuPolicyNever；macOS（WKWebView）没有公开的
// 关闭 GPU 合成接口，因此该开关在 macOS 上标记为不可用，由前端隐藏，改用「省电模式」。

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
	if lowPowerActive && lowPowerSupported() {
		return linuxpkg.WebviewGpuPolicyNever
	}
	return linuxpkg.WebviewGpuPolicyOnDemand
}

// LowPowerMode 前端查询当前低功耗模式状态；supported=false 表示当前平台没有该项。
func (a *App) LowPowerMode() map[string]interface{} {
	supported := lowPowerSupported()
	enabled := supported && a.getBool("lowPower", false)
	return map[string]interface{}{
		"enabled":   enabled,
		"active":    supported && lowPowerActive,
		"supported": supported,
	}
}

// SetLowPower 切换低功耗模式。GPU 策略只能在启动时决定，因此写盘后需重启生效。
func (a *App) SetLowPower(on bool) map[string]interface{} {
	if !lowPowerSupported() {
		return map[string]interface{}{
			"ok": false, "supported": false, "enabled": false, "restartRequired": false,
			"error": t3(
				"当前平台不支持关闭 GPU 加速，请使用省电模式",
				"Disabling GPU acceleration is not supported on this platform; use Power Saver instead",
				"このプラットフォームでは GPU アクセラレーションを無効にできません。省電力モードをご利用ください"),
		}
	}
	a.set("lowPower", on)
	a.saveState()
	needRestart := on != lowPowerActive
	return map[string]interface{}{"ok": true, "supported": true, "enabled": on, "restartRequired": needRestart}
}
