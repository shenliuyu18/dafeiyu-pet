//go:build windows

package main

import (
	"runtime"
	"syscall"
	"testing"
	"unsafe"
)

func TestShowPathsWaitForFirstFrame(t *testing.T) {
	tests := []struct {
		name string
		run  func(*App, uintptr)
	}{
		{name: "self heal", run: func(a *App, h uintptr) { a.selfHealWindow() }},
		{name: "fullscreen restore", run: func(a *App, h uintptr) { a.restoreAfterFullscreen(h) }},
		{name: "manual show", run: func(a *App, h uintptr) { a.showInactive() }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			runtime.LockOSThread()
			defer runtime.UnlockOSThread()
			user32 := syscall.NewLazyDLL("user32.dll")
			createWindow := user32.NewProc("CreateWindowExW")
			destroyWindow := user32.NewProc("DestroyWindow")
			cls, _ := syscall.UTF16PtrFromString("STATIC")
			title, _ := syscall.UTF16PtrFromString("first-frame-gate-test")
			h, _, err := createWindow.Call(0, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(title)), 0, 0, 0, 100, 100, 0, 0, 0, 0)
			if h == 0 {
				t.Fatalf("CreateWindowExW: %v", err)
			}
			defer destroyWindow.Call(h)
			a := &App{
				hwnd:     h,
				petInit:  true,
				workArea: RECT{Right: 100, Bottom: 100},
				state:    map[string]interface{}{"fullscreenHide": false},
				shown:    false,
			}
			tc.run(a, h)
			if vis, _, _ := procIsWindowVisible.Call(h); vis != 0 {
				t.Fatal("window became visible before the first-frame gate completed")
			}
			if tc.name == "self heal" {
				a.shown = true
				a.selfHealWindow()
				if vis, _, _ := procIsWindowVisible.Call(h); vis == 0 {
					t.Fatal("self heal did not show the window after the first-frame gate completed")
				}
			}
		})
	}
}

func TestSetFocusableDoesNotChangeVisibility(t *testing.T) {
	tests := []struct {
		name     string
		shown    bool
		hidden   bool
		fsHidden bool
	}{
		{name: "before first frame"},
		{name: "manually hidden", shown: true, hidden: true},
		{name: "fullscreen hidden", shown: true, fsHidden: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			runtime.LockOSThread()
			defer runtime.UnlockOSThread()
			user32 := syscall.NewLazyDLL("user32.dll")
			createWindow := user32.NewProc("CreateWindowExW")
			destroyWindow := user32.NewProc("DestroyWindow")
			cls, _ := syscall.UTF16PtrFromString("STATIC")
			title, _ := syscall.UTF16PtrFromString("focusable-visibility-test")
			h, _, err := createWindow.Call(0, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(title)), 0, 0, 0, 100, 100, 0, 0, 0, 0)
			if h == 0 {
				t.Fatalf("CreateWindowExW: %v", err)
			}
			defer destroyWindow.Call(h)
			a := &App{hwnd: h, shown: tc.shown, hidden: tc.hidden, fsHidden: tc.fsHidden}
			a.SetFocusable(true)
			if vis, _, _ := procIsWindowVisible.Call(h); vis != 0 {
				t.Fatal("SetFocusable changed window visibility")
			}
		})
	}
}

func TestManualShowAfterConsumedFirstFrameAttempt(t *testing.T) {
	for _, fallback := range []bool{false, true} {
		t.Run(map[bool]string{false: "frontend ready", true: "fallback done"}[fallback], func(t *testing.T) {
			runtime.LockOSThread()
			defer runtime.UnlockOSThread()
			user32 := syscall.NewLazyDLL("user32.dll")
			createWindow := user32.NewProc("CreateWindowExW")
			destroyWindow := user32.NewProc("DestroyWindow")
			cls, _ := syscall.UTF16PtrFromString("STATIC")
			title, _ := syscall.UTF16PtrFromString("consumed-first-frame-test")
			h, _, err := createWindow.Call(0, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(title)), 0, 0, 0, 100, 100, 0, 0, 0, 0)
			if h == 0 {
				t.Fatalf("CreateWindowExW: %v", err)
			}
			defer destroyWindow.Call(h)
			a := &App{
				hwnd:             h,
				workArea:         RECT{Right: 100, Bottom: 100},
				state:            map[string]interface{}{"fullscreenHide": false},
				hidden:           true,
				frontendReady:    !fallback,
				showFallbackDone: fallback,
			}
			a.showInactive()
			if vis, _, _ := procIsWindowVisible.Call(h); vis == 0 {
				t.Fatal("manual show did not recover after the first-frame attempt was consumed while hidden")
			}
		})
	}
}

func TestFullscreenSuppressionHidesVisibleWindow(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	user32 := syscall.NewLazyDLL("user32.dll")
	createWindow := user32.NewProc("CreateWindowExW")
	destroyWindow := user32.NewProc("DestroyWindow")
	cls, _ := syscall.UTF16PtrFromString("STATIC")
	title, _ := syscall.UTF16PtrFromString("fullscreen-suppress-visible-test")
	h, _, err := createWindow.Call(0, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(title)), 0, 0, 0, 100, 100, 0, 0, 0, 0)
	if h == 0 {
		t.Fatalf("CreateWindowExW: %v", err)
	}
	defer destroyWindow.Call(h)
	procShowWindow.Call(h, swShowNoActivate)
	a := &App{hwnd: h, shown: true}
	a.windowOpMu.Lock()
	a.suppressFullscreenLocked(h)
	a.windowOpMu.Unlock()
	if vis, _, _ := procIsWindowVisible.Call(h); vis != 0 {
		t.Fatal("fullscreen suppression changed state without hiding the native window")
	}
}

func TestFullscreenSuppressionCompletesPendingFirstFrame(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	user32 := syscall.NewLazyDLL("user32.dll")
	createWindow := user32.NewProc("CreateWindowExW")
	destroyWindow := user32.NewProc("DestroyWindow")
	cls, _ := syscall.UTF16PtrFromString("STATIC")
	title, _ := syscall.UTF16PtrFromString("fullscreen-suppress-first-frame-test")
	h, _, err := createWindow.Call(0, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(title)), 0, 0, 0, 100, 100, 0, 0, 0, 0)
	if h == 0 {
		t.Fatalf("CreateWindowExW: %v", err)
	}
	defer destroyWindow.Call(h)
	a := &App{
		hwnd:          h,
		workArea:      RECT{Right: 100, Bottom: 100},
		state:         map[string]interface{}{"fullscreenHide": false},
		hidden:        true,
		frontendReady: true,
		showPending:   true,
	}
	a.windowOpMu.Lock()
	a.suppressFullscreenLocked(h)
	a.windowOpMu.Unlock()
	if a.hidden || !a.fsHidden || !a.shown || a.showPending {
		t.Fatalf("fullscreen suppression state = hidden:%v fsHidden:%v shown:%v showPending:%v", a.hidden, a.fsHidden, a.shown, a.showPending)
	}
	if vis, _, _ := procIsWindowVisible.Call(h); vis != 0 {
		t.Fatal("window should remain hidden while fullscreen suppression is active")
	}
	a.restoreAfterFullscreen(h)
	if vis, _, _ := procIsWindowVisible.Call(h); vis == 0 {
		t.Fatal("window did not recover after leaving fullscreen")
	}
}

func TestFullscreenRestoreSkipsStaleOrHiddenState(t *testing.T) {
	for _, tc := range []struct {
		name     string
		hidden   bool
		fsHidden bool
	}{
		{name: "suppression already cleared"},
		{name: "manually hidden", hidden: true, fsHidden: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			runtime.LockOSThread()
			defer runtime.UnlockOSThread()
			user32 := syscall.NewLazyDLL("user32.dll")
			createWindow := user32.NewProc("CreateWindowExW")
			destroyWindow := user32.NewProc("DestroyWindow")
			cls, _ := syscall.UTF16PtrFromString("STATIC")
			title, _ := syscall.UTF16PtrFromString("fullscreen-restore-stale-test")
			h, _, err := createWindow.Call(0, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(title)), 0, 0, 0, 100, 100, 0, 0, 0, 0)
			if h == 0 {
				t.Fatalf("CreateWindowExW: %v", err)
			}
			defer destroyWindow.Call(h)
			a := &App{hwnd: h, shown: true, hidden: tc.hidden, fsHidden: tc.fsHidden}
			a.restoreAfterFullscreen(h)
			if vis, _, _ := procIsWindowVisible.Call(h); vis != 0 {
				t.Fatal("stale or manually hidden fullscreen restore showed the window")
			}
		})
	}
}

func TestFullscreenPollReadinessIncludesSuppressedWindow(t *testing.T) {
	a := &App{hwnd: 1, petInit: false, fsHidden: true}
	if !a.fullscreenPollReady() {
		t.Fatal("suppressed window must still be polled for fullscreen recovery")
	}
	a.fsHidden = false
	if a.fullscreenPollReady() {
		t.Fatal("uninitialized visible window should not be polled")
	}
}

func TestFirstShowReleasesFullscreenDecider(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	user32 := syscall.NewLazyDLL("user32.dll")
	createWindow := user32.NewProc("CreateWindowExW")
	destroyWindow := user32.NewProc("DestroyWindow")
	cls, _ := syscall.UTF16PtrFromString("STATIC")
	title, _ := syscall.UTF16PtrFromString("first-show-decider-test")
	h, _, err := createWindow.Call(0, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(title)), 0, 0, 0, 100, 100, 0, 0, 0, 0)
	if h == 0 {
		t.Fatalf("CreateWindowExW: %v", err)
	}
	defer destroyWindow.Call(h)
	a := &App{hwnd: h, workArea: RECT{Right: 100, Bottom: 100}, state: map[string]interface{}{"fullscreenHide": false}}
	a.fsDecider.suppress()
	a.windowOpMu.Lock()
	a.showPetWindowLocked(true)
	a.windowOpMu.Unlock()
	if a.fsDecider.hidden {
		t.Fatal("non-fullscreen first show left the fullscreen decider suppressed")
	}
}

func TestFullscreenRestoreRejectsStaleGeneration(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	user32 := syscall.NewLazyDLL("user32.dll")
	createWindow := user32.NewProc("CreateWindowExW")
	destroyWindow := user32.NewProc("DestroyWindow")
	cls, _ := syscall.UTF16PtrFromString("STATIC")
	title, _ := syscall.UTF16PtrFromString("fullscreen-generation-test")
	h, _, err := createWindow.Call(0, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(title)), 0, 0, 0, 100, 100, 0, 0, 0, 0)
	if h == 0 {
		t.Fatalf("CreateWindowExW: %v", err)
	}
	defer destroyWindow.Call(h)
	a := &App{hwnd: h, workArea: RECT{Right: 100, Bottom: 100}, shown: true, fsHidden: true, state: map[string]interface{}{"fullscreenHide": false}}
	a.windowOpMu.Lock()
	a.suppressFullscreenLocked(h)
	generation := a.fsGeneration
	a.windowOpMu.Unlock()
	a.restoreAfterFullscreenIfCurrent(h, generation+1)
	if vis, _, _ := procIsWindowVisible.Call(h); vis != 0 {
		t.Fatal("stale fullscreen decision showed the window")
	}
	a.restoreAfterFullscreenIfCurrent(h, generation)
	if vis, _, _ := procIsWindowVisible.Call(h); vis == 0 {
		t.Fatal("current fullscreen decision did not restore the window")
	}
}

func TestRaiseTopmostDoesNotShowHiddenWindow(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	user32 := syscall.NewLazyDLL("user32.dll")
	createWindow := user32.NewProc("CreateWindowExW")
	destroyWindow := user32.NewProc("DestroyWindow")
	cls, _ := syscall.UTF16PtrFromString("STATIC")
	title, _ := syscall.UTF16PtrFromString("raise-hidden-test")
	h, _, err := createWindow.Call(0, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(title)), 0, 0, 0, 100, 100, 0, 0, 0, 0)
	if h == 0 {
		t.Fatalf("CreateWindowExW: %v", err)
	}
	defer destroyWindow.Call(h)
	raiseTopmost(h)
	if vis, _, _ := procIsWindowVisible.Call(h); vis != 0 {
		t.Fatal("raiseTopmost showed a hidden window")
	}
}

func TestWindowRegionIsFull(t *testing.T) {
	user32 := syscall.NewLazyDLL("user32.dll")
	gdi32 := syscall.NewLazyDLL("gdi32.dll")
	createWindow := user32.NewProc("CreateWindowExW")
	destroyWindow := user32.NewProc("DestroyWindow")
	createRectRgn := gdi32.NewProc("CreateRectRgn")
	setWindowRgn := user32.NewProc("SetWindowRgn")

	cls, _ := syscall.UTF16PtrFromString("STATIC")
	title, _ := syscall.UTF16PtrFromString("region-test")
	h, _, err := createWindow.Call(0, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(title)), 0, 0, 0, 100, 100, 0, 0, 0, 0)
	if h == 0 {
		t.Fatalf("CreateWindowExW: %v", err)
	}
	defer destroyWindow.Call(h)

	rgn, _, _ := createRectRgn.Call(0, 0, 50, 50)
	if rgn == 0 {
		t.Fatal("CreateRectRgn failed")
	}
	if ok, _, _ := setWindowRgn.Call(h, rgn, 0); ok == 0 {
		t.Fatal("SetWindowRgn(pet region) failed")
	}
	if windowRegionIsFull(h) {
		t.Fatal("window with a partial region reported as full")
	}

	if ok, _, _ := setWindowRgn.Call(h, 0, 0); ok == 0 {
		t.Fatal("SetWindowRgn(full) failed")
	}
	if !windowRegionIsFull(h) {
		t.Fatal("window without a region should report full")
	}
}
