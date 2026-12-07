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
	t.Setenv("APPDATA", t.TempDir())

	prevActive := lowPowerActive
	lowPowerActive = false
	t.Cleanup(func() { lowPowerActive = prevActive })

	a := &App{state: map[string]interface{}{"lowPower": false}}
	a.statePath = filepath.Join(t.TempDir(), "dafeiyu-state.json")
	a.instancePath = filepath.Join(t.TempDir(), "inst.json")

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
