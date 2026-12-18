//go:build !windows

package main

// 非 Windows 更新后的自动重启：.deb / .dmg 安装完成后由用户完成替换，
// 这里起一个独立的 watcher 进程监视可执行文件是否被替换，替换后以 --restore-session
// 拉起新版本（恢复多开会话），与 Windows 更新脚本「等安装器退出再 --restore-session」对齐。

import (
	"os"
	"os/exec"
	"strconv"
	"time"
)

const updateRelaunchTimeout = 15 * time.Minute

func spawnUpdateRelaunchWatcher() {
	target := selfLaunchPath()
	if target == "" {
		return
	}
	st, err := os.Stat(target)
	if err != nil {
		return
	}
	// 用 selfLaunchPath 而不是 os.Executable：AppImage 下后者指向临时挂载点，
	// 旧进程退出后挂载会消失，watcher 必须从原始 AppImage 路径启动。
	cmd := exec.Command(target,
		"--update-relaunch-helper",
		"--update-target="+target,
		"--update-mtime="+strconv.FormatInt(st.ModTime().UnixNano(), 10),
		"--update-size="+strconv.FormatInt(st.Size(), 10),
	)
	cmd.SysProcAttr = detachProcAttr()
	if err := cmd.Start(); err != nil {
		crashLog("update", "无法启动重启监视器: "+err.Error())
		return
	}
	_ = cmd.Process.Release()
}

func runUpdateRelaunchHelper() {
	target := argValue("--update-target")
	if target == "" {
		return
	}
	mtime, _ := strconv.ParseInt(argValue("--update-mtime"), 10, 64)
	size, _ := strconv.ParseInt(argValue("--update-size"), 10, 64)
	deadline := time.Now().Add(updateRelaunchTimeout)
	changed := false
	for time.Now().Before(deadline) {
		time.Sleep(2 * time.Second)
		st, err := os.Stat(target)
		if err != nil {
			continue
		}
		if st.ModTime().UnixNano() != mtime || st.Size() != size {
			changed = true
			break
		}
	}
	if !changed {
		return
	}
	// 给安装器/旧进程收尾留一点时间
	time.Sleep(2 * time.Second)
	cmd := exec.Command(target, "--restore-session")
	cmd.SysProcAttr = detachProcAttr()
	if err := cmd.Start(); err != nil {
		crashLog("update", "更新后重启失败: "+err.Error())
		return
	}
	_ = cmd.Process.Release()
}
