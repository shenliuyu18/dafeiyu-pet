package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPowerOptsAtStartupReadsRootState(t *testing.T) {
	prevIso := isolatedMode
	isolatedMode = true
	t.Cleanup(func() { isolatedMode = prevIso })
	dir := t.TempDir()
	t.Setenv("APPDATA", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("HOME", dir)
	root := configRootDir()
	_ = os.MkdirAll(root, 0o755)
	_ = os.WriteFile(filepath.Join(root, "dafeiyu-state.json"), []byte(`{"lowPower": true}`), 0o644)
	if !powerOptsAtStartup() {
		t.Fatal("should read lowPower=true from root state")
	}
	_ = os.WriteFile(filepath.Join(root, "dafeiyu-state.json"), []byte(`{"lowPower": false}`), 0o644)
	if powerOptsAtStartup() {
		t.Fatal("should read lowPower=false")
	}
}

func TestSetLowPowerReportsRestartNeed(t *testing.T) {
	prevIso := isolatedMode
	isolatedMode = true
	t.Cleanup(func() { isolatedMode = prevIso })
	dir := t.TempDir()
	t.Setenv("APPDATA", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("HOME", dir)

	prevActive := lowPowerActive
	lowPowerActive = false
	t.Cleanup(func() { lowPowerActive = prevActive })

	a := &App{state: map[string]interface{}{"lowPower": false}}
	a.statePath = filepath.Join(t.TempDir(), "dafeiyu-state.json")
	a.instancePath = filepath.Join(t.TempDir(), "inst.json")

	if !lowPowerSupported() {
		// macOS 没有关闭 GPU 合成的公开接口：返回 unsupported，不落盘、不提示重启。
		r := a.SetLowPower(true)
		if r["ok"] != false || r["supported"] != false {
			t.Fatalf("unsupported platform should reject low power: %#v", r)
		}
		return
	}

	r := a.SetLowPower(true)
	if r["restartRequired"] != true {
		t.Fatalf("enabling when inactive should require restart: %#v", r)
	}
	lowPowerActive = true
	r = a.SetLowPower(true)
	if r["restartRequired"] != false {
		t.Fatalf("same state should not require restart: %#v", r)
	}
}
