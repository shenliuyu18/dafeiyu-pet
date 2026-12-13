package main

import "testing"

func TestFirstFrameReadyMarksFrontendReady(t *testing.T) {
	a := &App{}
	a.FirstFrameReady()
	if !a.frontendReady {
		t.Fatal("FirstFrameReady did not mark the frontend ready")
	}
	a.FirstFrameReady()
	if !a.frontendReady {
		t.Fatal("repeated FirstFrameReady cleared the ready flag")
	}
}

func TestPanelAndDragInvalidateFullscreenDecision(t *testing.T) {
	a := &App{state: defaultState()}
	a.SetPanel(true)
	panelGeneration := a.fsGeneration
	if panelGeneration == 0 {
		t.Fatal("opening a panel did not invalidate an in-flight fullscreen decision")
	}
	a.SetDragging(true)
	if a.fsGeneration <= panelGeneration {
		t.Fatal("starting a drag did not invalidate an in-flight fullscreen decision")
	}
}

func TestAllowedURL(t *testing.T) {
	allowed := []string{
		"https://github.com/shenliuyu18/dafeiyu-pet",
		"https://github.com/shenliuyu18/dafeiyu-pet/blob/main/CHANGELOG.md",
		"https://gh-proxy.org/https://github.com/shenliuyu18/dafeiyu-pet/releases/download/v1.4.1/dafeiyu-pet-1.4.1-setup.exe",
		"https://wwaql.lanzouu.com/b01i5xmkri",
	}
	for _, u := range allowed {
		if !allowedURL(u) {
			t.Fatalf("allowedURL(%q) = false, want true", u)
		}
	}
	blocked := []string{
		"https://wwaql.lanzouu.com/b01i5xmkri.evil.example",
		"https://wwaql.lanzouu.com.evil.example/b01i5xmkri",
		"http://wwaql.lanzouu.com/b01i5xmkri",
		"https://github.com/shenliuyu18/dafeiyu-pet-evil",
	}
	for _, u := range blocked {
		if allowedURL(u) {
			t.Fatalf("allowedURL(%q) = true, want false", u)
		}
	}
}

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
