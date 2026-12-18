//go:build !windows

package main

// 非 Windows 的跨进程命名锁：用 flock 锁住配置目录下的锁文件。
// 与 Windows 命名互斥同一语义：最多等 3 秒，避免个别进程卡死时无限等待。

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

func lockFilePath(name string) string {
	sum := sha256.Sum256([]byte(name))
	safe := strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			return r
		}
		return '_'
	}, name)
	if len(safe) > 40 {
		safe = safe[:40]
	}
	dir := filepath.Join(configRootDir(), "locks")
	_ = os.MkdirAll(dir, 0o755)
	return filepath.Join(dir, safe+"-"+hex.EncodeToString(sum[:6])+".lock")
}

func lockNamed(name string) func() {
	p := lockFilePath(name)
	f, err := os.OpenFile(p, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		crashLog("lock", "open failed: "+err.Error())
		return func() {}
	}
	deadline := time.Now().Add(3 * time.Second)
	for {
		if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err == nil {
			return func() {
				_ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
				_ = f.Close()
			}
		}
		if time.Now().After(deadline) {
			_ = f.Close()
			crashLog("lock", "acquire timeout: "+name)
			return func() {}
		}
		time.Sleep(20 * time.Millisecond)
	}
}
