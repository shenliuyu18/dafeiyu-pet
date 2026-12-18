//go:build !windows

package main

import (
	"testing"
	"time"
)

// isolateTestConfig 把 os.UserConfigDir 指向临时目录：Linux 看 XDG_CONFIG_HOME，
// macOS 看 $HOME/Library/Application Support，两者都设，避免测试写到真实用户配置。
func isolateTestConfig(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("HOME", dir)
}

func TestRestoreSlotsRoundTrip(t *testing.T) {
	prev := isolatedMode
	isolatedMode = true
	t.Cleanup(func() { isolatedMode = prev })
	isolateTestConfig(t)
	if got := readRestoreSlots(); len(got) != 0 {
		t.Fatalf("missing restore file should be empty, got %#v", got)
	}
	writeRestoreSlots([]int{3, 1, 3, 99, 0})
	got := readRestoreSlots()
	if len(got) != 2 || got[0] != 1 || got[1] != 3 {
		t.Fatalf("restore slots = %#v", got)
	}
}

func TestRestoreSnapshotKeepsAllSlotsThroughQuit(t *testing.T) {
	prevIso := isolatedMode
	isolatedMode = true
	t.Cleanup(func() { isolatedMode = prevIso })
	isolateTestConfig(t)
	prevSlot := instanceSlot
	t.Cleanup(func() { instanceSlot = prevSlot })

	writeRestoreSlots([]int{1, 3, 4})
	snapshotRestoreForRestart()
	rf := readRestoreState()
	if !rf.PendingRestart || len(rf.Slots) != 3 {
		t.Fatalf("snapshot = %#v", rf)
	}
	for _, s := range []int{4, 3} {
		instanceSlot = s
		removeRestoreSlot()
		if got := readRestoreSlots(); len(got) != 3 {
			t.Fatalf("slot %d quit dropped slots: %#v", s, got)
		}
	}
	instanceSlot = 5
	addRestoreSlot()
	if got := readRestoreSlots(); len(got) != 3 {
		t.Fatalf("addRestoreSlot clobbered snapshot: %#v", got)
	}
	clearRestartSnapshot()
	if readRestoreState().PendingRestart {
		t.Fatal("pendingRestart should be cleared")
	}
	instanceSlot = 1
	removeRestoreSlot()
	if got := readRestoreSlots(); len(got) != 2 || got[0] != 3 || got[1] != 4 {
		t.Fatalf("after clear, quit should drop only own slot: %#v", got)
	}
}

func TestMissingRestoreSlotsSkipsRunning(t *testing.T) {
	slots := []int{1, 2, 3, 4}
	alive := func(slot int) bool { return slot == 1 || slot == 3 }
	got := missingRestoreSlots(slots, alive)
	if len(got) != 2 || got[0] != 2 || got[1] != 4 {
		t.Fatalf("missingRestoreSlots = %#v, want [2 4]", got)
	}
}

func TestShouldReportSlotLimit(t *testing.T) {
	if shouldReportSlotLimit(2) {
		t.Fatal("preferred-slot restore failure must not show the limit dialog")
	}
	if !shouldReportSlotLimit(0) {
		t.Fatal("normal launch slot failure should report the limit")
	}
}

func TestInstanceLaunchArgsInheritsFlags(t *testing.T) {
	prevIso := isolatedMode
	isolatedMode = true
	t.Cleanup(func() { isolatedMode = prevIso })
	args := instanceLaunchArgs("--slot=2")
	found := false
	for _, a := range args {
		if a == "--isolated" {
			found = true
		}
	}
	if !found {
		t.Fatalf("instanceLaunchArgs should inherit --isolated: %#v", args)
	}
}

func TestLockNamedSerializes(t *testing.T) {
	prev := isolatedMode
	isolatedMode = true
	t.Cleanup(func() { isolatedMode = prev })
	isolateTestConfig(t)
	unlock := lockNamed("restore-test")
	acquired := make(chan struct{})
	go func() {
		u := lockNamed("restore-test")
		close(acquired)
		u()
	}()
	select {
	case <-acquired:
		t.Fatal("second lockNamed acquired while first still held")
	case <-time.After(120 * time.Millisecond):
	}
	unlock()
	select {
	case <-acquired:
	case <-time.After(2 * time.Second):
		t.Fatal("second lockNamed did not acquire after release")
	}
}

func TestParsePmsetPower(t *testing.T) {
	cases := []struct {
		out   string
		onAC  bool
		known bool
	}{
		{"Now drawing from 'AC Power'\n -InternalBattery-0 (id=1)\t100%; charged;", true, true},
		{"Now drawing from 'Battery Power'\n -InternalBattery-0 (id=1)\t80%; discharging;", false, true},
		{"unexpected output\n", true, false},
		{"", true, false},
	}
	for _, c := range cases {
		onAC, known := parsePmsetPower(c.out)
		if onAC != c.onAC || known != c.known {
			t.Fatalf("parsePmsetPower(%q) = (%v,%v), want (%v,%v)", c.out, onAC, known, c.onAC, c.known)
		}
	}
}
