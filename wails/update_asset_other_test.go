//go:build !windows

package main

import (
	"os"
	goruntime "runtime"
	"testing"
)

func TestNonWindowsUpdateAssetMatch(t *testing.T) {
	os.Unsetenv("APPIMAGE")
	isMac := goruntime.GOOS == "darwin"
	cases := []struct {
		name string
		lite bool
		want bool
	}{
		{"dafeiyu-pet_1.6.0_amd64.AppImage", false, !isMac},
		{"dafeiyu-pet_1.6.0_amd64.deb", false, !isMac},
		{"dafeiyu-pet_1.6.0_universal.dmg", false, isMac},
		{"dafeiyu-pet-lite_1.6.0_universal.dmg", true, isMac},
		{"dafeiyu-pet-lite_1.6.0_universal.dmg", false, false},
		{"dafeiyu-pet-setup.exe", false, false},
		{"dafeiyu-pet-lite_1.6.0_amd64.deb", false, false},
		{"dafeiyu-pet-lite_1.6.0_amd64.deb", true, !isMac},
		{"random.zip", false, false},
	}
	for _, c := range cases {
		if got := assetMatchesVariant(c.name, c.lite); got != c.want {
			t.Errorf("assetMatchesVariant(%q, %v)=%v want %v", c.name, c.lite, got, c.want)
		}
	}
	if got := defaultUpdateAssetName(); isMac {
		want := "dafeiyu-pet_universal.dmg"
		if isLite() {
			want = "dafeiyu-pet-lite_universal.dmg"
		}
		if got != want {
			t.Fatalf("defaultUpdateAssetName() = %q, want %q", got, want)
		}
	}

	if !isMac {
		// 以 AppImage 运行时只接受 AppImage，不能把自身替换成 deb。
		os.Setenv("APPIMAGE", "/opt/dafeiyu.AppImage")
		defer os.Unsetenv("APPIMAGE")
		if assetMatchesVariant("dafeiyu-pet_1.6.0_amd64.AppImage", false) != true {
			t.Fatal("AppImage should match while running as AppImage")
		}
		if assetMatchesVariant("dafeiyu-pet_1.6.0_amd64.deb", false) {
			t.Fatal("deb must not match while running as AppImage")
		}
	} else if assetMatchesVariant("dafeiyu-pet_1.6.0_amd64.AppImage", false) {
		t.Fatal("macOS should only pick dmg assets")
	}
}
