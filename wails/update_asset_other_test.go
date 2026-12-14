//go:build !windows

package main

import (
	"os"
	goruntime "runtime"
	"testing"
)

func TestNonWindowsUpdateAssetMatch(t *testing.T) {
	os.Unsetenv("APPIMAGE")
	cases := []struct {
		name string
		lite bool
		want bool
	}{
		{"dafeiyu-pet_1.6.0_amd64.AppImage", false, true},
		{"dafeiyu-pet_1.6.0_amd64.deb", false, true},
		{"dafeiyu-pet_1.6.0_universal.dmg", false, goruntime.GOOS == "darwin"},
		{"dafeiyu-pet-setup.exe", false, false},
		{"dafeiyu-pet-lite_1.6.0_amd64.deb", false, false},
		{"dafeiyu-pet-lite_1.6.0_amd64.deb", true, true},
		{"random.zip", false, false},
	}
	for _, c := range cases {
		if got := assetMatchesVariant(c.name, c.lite); got != c.want {
			t.Errorf("assetMatchesVariant(%q, %v)=%v want %v", c.name, c.lite, got, c.want)
		}
	}

	// 以 AppImage 运行时只接受 AppImage，不能把自身替换成 deb。
	os.Setenv("APPIMAGE", "/opt/dafeiyu.AppImage")
	defer os.Unsetenv("APPIMAGE")
	if assetMatchesVariant("dafeiyu-pet_1.6.0_amd64.AppImage", false) != true {
		t.Fatal("AppImage should match while running as AppImage")
	}
	if assetMatchesVariant("dafeiyu-pet_1.6.0_amd64.deb", false) {
		t.Fatal("deb must not match while running as AppImage")
	}
}
