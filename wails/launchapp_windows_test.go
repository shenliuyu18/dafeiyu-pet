//go:build windows

package main

import "testing"

func TestLaunchAppValueOK(t *testing.T) {
	allowed := []string{
		"",
		`C:\Tools\App.exe`,
		`C:\Program Files\Tool\App.lnk`,
		`D:\a&b\App.EXE`,
	}
	for _, p := range allowed {
		if !launchAppValueOK(p) {
			t.Fatalf("launchAppValueOK(%q) = false, want true", p)
		}
	}
	blocked := []string{
		`\\server\share\App.exe`,
		`C:\Tools\run.bat`,
		`C:\Tools\run.cmd`,
		`C:\Tools\App.exe `,
	}
	for _, p := range blocked {
		if launchAppValueOK(p) {
			t.Fatalf("launchAppValueOK(%q) = true, want false", p)
		}
	}
}
