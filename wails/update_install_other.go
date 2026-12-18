//go:build !windows

package main

// 非 Windows 的更新安装：
//   - 正在以 AppImage 运行：下载完成后原子替换自身，并在退出后重新拉起；
//   - .deb / .dmg：交给系统默认程序打开，由用户完成安装（本版不做静默提权）。

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"strings"
	"syscall"
)

func (a *App) spawnInteractiveUpdate(installer string) bool {
	spawnUpdateRelaunchWatcher()
	return openUpdateFile(installer)
}

func (a *App) spawnSilentUpdate(installer string) bool {
	if goruntime.GOOS == "linux" && strings.HasSuffix(strings.ToLower(installer), ".appimage") {
		if target := strings.TrimSpace(os.Getenv("APPIMAGE")); target != "" {
			return replaceAppImage(installer, target)
		}
	}
	spawnUpdateRelaunchWatcher()
	return openUpdateFile(installer)
}

func openUpdateFile(path string) bool {
	var cmd *exec.Cmd
	if goruntime.GOOS == "darwin" {
		cmd = exec.Command("open", path)
	} else {
		cmd = exec.Command("xdg-open", path)
	}
	return cmd.Start() == nil
}

// replaceAppImage 原子替换正在运行的 AppImage，并在旧进程退出后重新拉起新版本。
func replaceAppImage(newPath, target string) bool {
	if err := swapAppImage(newPath, target); err != nil {
		crashLog("update", "替换 AppImage 失败: "+err.Error())
		return false
	}
	// 等旧进程退出后再拉起新版本（Installer 调用方随后会 broadcast quit）。
	relaunch := exec.Command("sh", "-c", `sleep 3; exec "$1" --restore-session`, "sh", target)
	relaunch.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := relaunch.Start(); err != nil {
		crashLog("update", fmt.Sprintf("重新拉起失败: %v", err))
	}
	return true
}

// swapAppImage 把 newPath 复制到 target 同目录的临时文件并原子改名覆盖 target。
func swapAppImage(newPath, target string) error {
	tmp := target + ".new"
	src, err := os.Open(newPath)
	if err != nil {
		return err
	}
	defer src.Close()
	dst, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
	if err != nil {
		return err
	}
	if _, err = io.Copy(dst, src); err != nil {
		_ = dst.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err = dst.Close(); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if err = os.Chmod(tmp, 0o755); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if err = os.Rename(tmp, target); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

// 触发下载后落盘路径所在目录（供调试/日志使用）。
func updateCacheDir() string { return filepath.Join(os.TempDir(), "dafeiyu-update") }
