//go:build windows

package main

import (
	"path/filepath"
	"strings"
)

func assetMatchesVariant(name string, lite bool) bool {
	base := strings.ToLower(filepath.Base(strings.TrimSpace(name)))
	if !strings.HasSuffix(base, "setup.exe") {
		return false
	}
	if lite {
		return strings.HasPrefix(base, "dafeiyu-pet-lite-")
	}
	return strings.HasPrefix(base, "dafeiyu-pet-") && !strings.Contains(base, "lite")
}

func defaultUpdateAssetName() string {
	if isLite() {
		return "dafeiyu-pet-lite-setup.exe"
	}
	return "dafeiyu-pet-setup.exe"
}
