//go:build !windows

package main

// 非 Windows 的更新包匹配：Linux 用 AppImage / deb，macOS 用 dmg。
// 正在以 AppImage 运行时只接受 AppImage，避免把自己替换成 deb。

import (
	"os"
	"path/filepath"
	goruntime "runtime"
	"strings"
)

func updateAssetExts() []string {
	if goruntime.GOOS == "darwin" {
		return []string{".dmg"}
	}
	if strings.TrimSpace(os.Getenv("APPIMAGE")) != "" {
		return []string{".appimage"}
	}
	return []string{".appimage", ".deb"}
}

func assetMatchesVariant(name string, lite bool) bool {
	base := strings.ToLower(filepath.Base(strings.TrimSpace(name)))
	if !strings.HasPrefix(base, "dafeiyu-pet") {
		return false
	}
	if lite != strings.Contains(base, "lite") {
		return false
	}
	for _, ext := range updateAssetExts() {
		if strings.HasSuffix(base, ext) {
			return true
		}
	}
	return false
}

func defaultUpdateAssetName() string {
	if goruntime.GOOS == "darwin" {
		if isLite() {
			return "dafeiyu-pet-lite_universal.dmg"
		}
		return "dafeiyu-pet_universal.dmg"
	}
	if isLite() {
		return "dafeiyu-pet-lite_amd64.AppImage"
	}
	return "dafeiyu-pet_amd64.AppImage"
}
