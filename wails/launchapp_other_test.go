//go:build !windows

package main

import (
	"strings"
	"testing"
)

func TestLaunchAppValueOKOther(t *testing.T) {
	allowed := []string{
		"",
		"/Applications/Test.app",
		"/usr/bin/gedit",
		"/home/me/My App/run.sh",
	}
	for _, p := range allowed {
		if !launchAppValueOK(p) {
			t.Fatalf("launchAppValueOK(%q) = false, want true", p)
		}
	}
	blocked := []string{
		"relative/app",
		"/usr/../etc/passwd",
		"C:\\Tools\\App.exe",
		"/" + strings.Repeat("a", 1100),
	}
	for _, p := range blocked {
		if launchAppValueOK(p) {
			t.Fatalf("launchAppValueOK(%q) = true, want false", p)
		}
	}
}
