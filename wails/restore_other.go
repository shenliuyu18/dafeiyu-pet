//go:build !windows

package main

// 非 Windows 的多开会话恢复（与 Windows instance.go 同一套 restore.json 语义）：
// 记录存活槽位；开机自启 / 更新后按快照原样拉起多只宠物。

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"sort"
	"strings"
	"syscall"
	"time"
)

func restoreSlotsPath() string { return filepath.Join(configRootDir(), "restore.json") }

type restoreFile struct {
	Slots          []int `json:"slots"`
	PendingRestart bool  `json:"pendingRestart,omitempty"`
}

func readRestoreSlots() []int {
	b, err := os.ReadFile(restoreSlotsPath())
	if err != nil {
		return nil
	}
	var rf restoreFile
	if json.Unmarshal(b, &rf) != nil {
		return nil
	}
	seen := map[int]bool{}
	out := make([]int, 0, len(rf.Slots))
	for _, s := range rf.Slots {
		if s >= 1 && s <= maxInstances && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	sort.Ints(out)
	return out
}

func writeRestoreState(rf restoreFile) {
	rf.Slots = append([]int(nil), rf.Slots...)
	sort.Ints(rf.Slots)
	uniq := rf.Slots[:0]
	for i, s := range rf.Slots {
		if i == 0 || s != rf.Slots[i-1] {
			uniq = append(uniq, s)
		}
	}
	rf.Slots = uniq
	b, err := json.Marshal(rf)
	if err != nil {
		return
	}
	_ = writeFileAtomic(restoreSlotsPath(), b)
}

func writeRestoreSlots(slots []int) {
	writeRestoreState(restoreFile{Slots: slots})
}

func readRestoreState() restoreFile {
	var rf restoreFile
	b, err := os.ReadFile(restoreSlotsPath())
	if err != nil {
		return rf
	}
	_ = json.Unmarshal(b, &rf)
	return rf
}

func snapshotRestoreForRestart() {
	unlock := lockNamed(baseInstanceName() + "-restore")
	defer unlock()
	slots := aliveSlots()
	if len(slots) == 0 {
		slots = readRestoreSlots()
	}
	if len(slots) == 0 {
		slots = []int{instanceSlot}
	}
	writeRestoreState(restoreFile{Slots: slots, PendingRestart: true})
}

func clearRestartSnapshot() {
	unlock := lockNamed(baseInstanceName() + "-restore")
	defer unlock()
	rf := readRestoreState()
	if rf.PendingRestart {
		rf.PendingRestart = false
		writeRestoreState(rf)
	}
}

func addRestoreSlot() {
	unlock := lockNamed(baseInstanceName() + "-restore")
	defer unlock()
	rf := readRestoreState()
	if rf.PendingRestart {
		return
	}
	for _, s := range rf.Slots {
		if s == instanceSlot {
			return
		}
	}
	writeRestoreState(restoreFile{Slots: append(rf.Slots, instanceSlot)})
}

func removeRestoreSlot() {
	unlock := lockNamed(baseInstanceName() + "-restore")
	defer unlock()
	rf := readRestoreState()
	if rf.PendingRestart {
		return
	}
	out := make([]int, 0, len(rf.Slots))
	for _, s := range rf.Slots {
		if s != instanceSlot {
			out = append(out, s)
		}
	}
	if len(out) == 0 {
		out = []int{1}
	}
	writeRestoreState(restoreFile{Slots: out})
}

func missingRestoreSlots(slots []int, alive func(int) bool) []int {
	out := make([]int, 0, len(slots))
	for _, slot := range slots {
		if !alive(slot) {
			out = append(out, slot)
		}
	}
	return out
}

func shouldReportSlotLimit(preferred int) bool { return preferred == 0 }

// instanceLaunchArgs 子进程必须继承隔离模式与调试开关（与 Windows 对齐）。
func instanceLaunchArgs(extra ...string) []string {
	args := append([]string(nil), extra...)
	if isolatedMode {
		args = append(args, "--isolated")
	}
	if hasArg("--dev-debug") {
		args = append(args, "--dev-debug")
	}
	return args
}

// selfLaunchPath 返回可执行文件路径：AppImage 运行时 os.Executable 指向临时挂载点，必须用原始路径。
func selfLaunchPath() string {
	if goruntime.GOOS == "linux" {
		if p := strings.TrimSpace(os.Getenv("APPIMAGE")); p != "" {
			return p
		}
	}
	p, err := os.Executable()
	if err != nil {
		return ""
	}
	return p
}

func detachProcAttr() *syscall.SysProcAttr {
	if goruntime.GOOS == "darwin" {
		return &syscall.SysProcAttr{}
	}
	return &syscall.SysProcAttr{Setsid: true}
}

// runRestoreSession 按上次会话拉起每组槽位，本身不建窗口；由 --restore-session / --autostart 触发。
func runRestoreSession() {
	slots := readRestoreSlots()
	if len(slots) == 0 {
		slots = []int{1}
	}
	slots = missingRestoreSlots(slots, slotAlive)
	if len(slots) == 0 {
		clearRestartSnapshot()
		return
	}
	exe := selfLaunchPath()
	if exe == "" {
		return
	}
	for i, s := range slots {
		cmd := exec.Command(exe, instanceLaunchArgs(fmt.Sprintf("--slot=%d", s))...)
		cmd.SysProcAttr = detachProcAttr()
		_ = cmd.Start()
		if i < len(slots)-1 {
			time.Sleep(300 * time.Millisecond)
		}
	}
	time.AfterFunc(1500*time.Millisecond, clearRestartSnapshot)
}

func runResumeRestartHelper() {
	// 休眠唤醒重启要等旧实例彻底退出（4 秒）；低功耗切换等用户操作后的重启 1.2 秒足够。
	if hasArg("--restart-helper") {
		time.Sleep(1200 * time.Millisecond)
	} else {
		time.Sleep(4 * time.Second)
	}
	exe := selfLaunchPath()
	if exe == "" {
		crashLog("power", "读取重启目标失败")
		return
	}
	slot := 0
	for _, a := range os.Args[1:] {
		if strings.HasPrefix(a, "--slot=") {
			var n int
			if _, err := fmt.Sscanf(strings.TrimPrefix(a, "--slot="), "%d", &n); err == nil {
				slot = n
			}
		}
	}
	args := instanceLaunchArgs()
	if slot >= 1 && slot <= maxInstances {
		args = append(args, fmt.Sprintf("--slot=%d", slot))
	}
	cmd := exec.Command(exe, args...)
	cmd.SysProcAttr = detachProcAttr()
	if err := cmd.Start(); err != nil {
		crashLog("power", "重启失败: "+err.Error())
	}
}

// ---------------- 原生提示框（macOS osascript / Linux zenity、kdialog 或 xmessage） ----------------

func nativeDialogAvailable() bool {
	switch goruntime.GOOS {
	case "darwin":
		_, err := exec.LookPath("osascript")
		return err == nil
	default:
		for _, tool := range []string{"zenity", "kdialog", "xmessage"} {
			if _, err := exec.LookPath(tool); err == nil {
				return true
			}
		}
		return false
	}
}

func infoBox(text string) {
	if goruntime.GOOS == "darwin" {
		script := fmt.Sprintf("display alert %q message %q as informational", appName(), text)
		if err := exec.Command("osascript", "-e", script).Run(); err == nil {
			return
		}
		crashLog("info", text)
		return
	}
	if _, err := exec.LookPath("zenity"); err == nil {
		if exec.Command("zenity", "--info", "--title", appName(), "--text", text).Run() == nil {
			return
		}
	} else if _, err := exec.LookPath("kdialog"); err == nil {
		if exec.Command("kdialog", "--title", appName(), "--msgbox", text).Run() == nil {
			return
		}
	} else if _, err := exec.LookPath("xmessage"); err == nil {
		// deb 的 x11-utils 自带 xmessage；zenity/kdialog 缺失时用它兜底。
		if exec.Command("xmessage", "-center", "-title", appName(), text).Run() == nil {
			return
		}
	}
	crashLog("info", text)
}

func confirmBox(text string) bool {
	if goruntime.GOOS == "darwin" {
		script := fmt.Sprintf("display dialog %q buttons {\"取消\", \"确定\"} default button \"确定\" with title %q", text, appName())
		out, err := exec.Command("osascript", "-e", script).Output()
		if err == nil {
			return strings.Contains(string(out), "确定")
		}
		crashLog("confirm", text)
		return true
	}
	if _, err := exec.LookPath("zenity"); err == nil {
		err := exec.Command("zenity", "--question", "--title", appName(), "--text", text).Run()
		if err == nil {
			return true
		}
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 1 {
			return false
		}
		crashLog("confirm", text)
		return true
	}
	if _, err := exec.LookPath("kdialog"); err == nil {
		err := exec.Command("kdialog", "--title", appName(), "--yesno", text).Run()
		if err == nil {
			return true
		}
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 1 {
			return false
		}
		crashLog("confirm", text)
		return true
	}
	if _, err := exec.LookPath("xmessage"); err == nil {
		// xmessage 的退出码等于被点按钮的值：0=确定，1=取消。
		err := exec.Command("xmessage", "-center", "-title", appName(),
			"-buttons", "取消:1,确定:0", text).Run()
		if err == nil {
			return true
		}
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 1 {
			return false
		}
		crashLog("confirm", text)
		return true
	}
	crashLog("confirm", text)
	return true
}
