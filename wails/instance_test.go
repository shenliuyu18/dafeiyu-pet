//go:build windows

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"sync"
	"testing"
	"time"
)

func TestSlotMutexNames(t *testing.T) {
	prevLite, prevIso := Variant, isolatedMode
	t.Cleanup(func() { Variant, isolatedMode = prevLite, prevIso })
	Variant, isolatedMode = "full", false
	if got := slotMutexName(1); got != `Global\dafeiyu-desktop-pet-wails` {
		t.Fatalf("slot 1 name = %q", got)
	}
	if got := slotMutexName(3); got != `Global\dafeiyu-desktop-pet-wails-slot3` {
		t.Fatalf("slot 3 name = %q", got)
	}
	Variant = "lite"
	if got := slotMutexName(2); got != `Global\dafeiyu-desktop-pet-wails-lite-slot2` {
		t.Fatalf("lite slot 2 name = %q", got)
	}
}

func TestBroadcastToRunsConcurrentlyAndSkipsSelf(t *testing.T) {
	slots := []int{1, 2, 3, 4}
	started := make(chan int, len(slots))
	release := make(chan struct{})
	var releaseOnce sync.Once
	releaseAll := func() { releaseOnce.Do(func() { close(release) }) }
	done := make(chan struct{})
	go func() {
		broadcastTo(slots, 1, "quit", func(slot int, cmd string, body []byte) ([]byte, error) {
			if cmd != "quit" || body != nil {
				t.Errorf("broadcast argument = (%q, %v), want (quit, nil)", cmd, body)
			}
			started <- slot
			<-release
			return []byte("ok"), nil
		})
		close(done)
	}()
	t.Cleanup(func() {
		releaseAll()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Error("broadcast goroutine did not exit during cleanup")
		}
	})

	want := map[int]bool{2: true, 3: true, 4: true}
	timer := time.NewTimer(2 * time.Second)
	defer timer.Stop()
	for len(want) > 0 {
		select {
		case slot := <-started:
			if !want[slot] {
				t.Fatalf("unexpected or duplicate broadcast target %d", slot)
			}
			delete(want, slot)
		case <-timer.C:
			t.Fatalf("broadcast targets did not start concurrently; remaining %v", want)
		}
	}
	releaseAll()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("broadcast did not finish after targets were released")
	}
}

func TestTrayBroadcastQueueCoalescesPendingIntentInOrder(t *testing.T) {
	started := make(chan string, 4)
	releaseFirst := make(chan struct{})
	var releaseOnce sync.Once
	release := func() { releaseOnce.Do(func() { close(releaseFirst) }) }
	var firstMu sync.Mutex
	first := true
	q := newTrayBroadcastQueue(func(cmd string) {
		firstMu.Lock()
		block := first
		first = false
		firstMu.Unlock()
		started <- cmd
		if block {
			<-releaseFirst
		}
	})
	t.Cleanup(func() {
		release()
		q.close(2 * time.Second)
	})

	q.enqueue("show")
	select {
	case cmd := <-started:
		if cmd != "show" {
			t.Fatalf("first command = %q, want show", cmd)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("first tray broadcast did not start")
	}
	q.enqueue("hide")
	q.enqueue("show")
	release()
	if !q.close(2 * time.Second) {
		t.Fatal("tray broadcast queue did not drain")
	}
	if len(started) != 1 {
		t.Fatalf("queued command count = %d, want 1", len(started))
	}
	if cmd := <-started; cmd != "show" {
		t.Fatalf("last command = %q, want latest intent show", cmd)
	}
}

func TestTrayBroadcastQueueCloseDrainsPendingAndRejectsNew(t *testing.T) {
	started := make(chan string, 4)
	releaseFirst := make(chan struct{})
	var releaseOnce sync.Once
	release := func() { releaseOnce.Do(func() { close(releaseFirst) }) }
	var firstMu sync.Mutex
	first := true
	q := newTrayBroadcastQueue(func(cmd string) {
		firstMu.Lock()
		block := first
		first = false
		firstMu.Unlock()
		started <- cmd
		if block {
			<-releaseFirst
		}
	})
	t.Cleanup(func() {
		release()
		q.close(2 * time.Second)
	})

	q.enqueue("hide")
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("first tray broadcast did not start")
	}
	q.enqueue("show")
	closed := make(chan bool, 1)
	go func() { closed <- q.close(2 * time.Second) }()
	select {
	case <-closed:
		t.Fatal("close returned before the running broadcast finished")
	case <-time.After(50 * time.Millisecond):
	}
	release()
	select {
	case ok := <-closed:
		if !ok {
			t.Fatal("close did not drain the pending broadcast")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("close did not return after draining")
	}
	if cmd := <-started; cmd != "show" {
		t.Fatalf("drained command = %q, want show", cmd)
	}
	q.enqueue("hide")
	select {
	case cmd := <-started:
		t.Fatalf("command %q was accepted after close", cmd)
	case <-time.After(50 * time.Millisecond):
	}
}

func TestTrayBroadcastQueueCloseIsBounded(t *testing.T) {
	started := make(chan string, 1)
	release := make(chan struct{})
	q := newTrayBroadcastQueue(func(cmd string) {
		started <- cmd
		<-release
	})
	t.Cleanup(func() {
		close(release)
		q.close(2 * time.Second)
	})
	q.enqueue("show")
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("tray broadcast did not start")
	}
	if q.close(20 * time.Millisecond) {
		t.Fatal("close should time out while a broadcast is blocked")
	}
}

func TestReloadSharedBumpsFullscreenGenerationOnlyOnChange(t *testing.T) {
	prevIso := isolatedMode
	isolatedMode = true
	t.Cleanup(func() { isolatedMode = prevIso })
	dir := t.TempDir()
	t.Setenv("APPDATA", dir)
	path := filepath.Join(dir, "dafeiyu-state.json")
	a := &App{state: defaultState(), statePath: path}
	write := func(value string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(`{"fullscreenHide":`+value+`}`), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("false")
	a.reloadShared()
	first := a.fsGeneration
	if first == 0 {
		t.Fatal("reloadShared did not invalidate an in-flight fullscreen decision")
	}
	write("false")
	a.reloadShared()
	if a.fsGeneration != first {
		t.Fatal("unchanged fullscreenHide reload incremented the generation")
	}
	write("true")
	a.reloadShared()
	if a.fsGeneration <= first {
		t.Fatal("changed fullscreenHide reload did not increment the generation")
	}
}

func TestStateSplitKeepsRuntimeFieldsOutOfShared(t *testing.T) {
	st := defaultState()
	shared := splitSharedState(st)
	runtime := splitRuntimeState(st)
	for k := range runtimeStateKeys {
		if _, ok := shared[k]; ok {
			t.Fatalf("shared state still contains runtime key %q", k)
		}
		if _, ok := runtime[k]; !ok {
			t.Fatalf("runtime state missing key %q", k)
		}
	}
	if _, ok := shared["lang"]; !ok {
		t.Fatal("shared state should keep lang")
	}
}

func TestRuntimeStatePathUsesSlotNumber(t *testing.T) {
	prev := instanceSlot
	instanceSlot = 4
	t.Cleanup(func() { instanceSlot = prev })
	a := &App{statePath: filepath.Join(t.TempDir(), "dafeiyu-state.json")}
	want := filepath.Join(filepath.Dir(a.statePath), "instances", "4", "dafeiyu-state.json")
	if got := a.runtimeStatePath(); got != want {
		t.Fatalf("runtimeStatePath = %q, want %q", got, want)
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

func TestRestoreSlotFailureIsSilent(t *testing.T) {
	if shouldReportSlotLimit(2) {
		t.Fatal("preferred-slot restore failure must not show the 16-pet limit dialog")
	}
	if !shouldReportSlotLimit(0) {
		t.Fatal("normal launch slot failure should still report the limit")
	}
}

func TestRestoreSlotsRoundTrip(t *testing.T) {
	prevIso := isolatedMode
	isolatedMode = true
	t.Cleanup(func() { isolatedMode = prevIso })
	t.Setenv("APPDATA", t.TempDir())
	if got := readRestoreSlots(); len(got) != 0 {
		t.Fatalf("missing restore file should be empty, got %#v", got)
	}
	writeRestoreSlots([]int{3, 1, 3, 99, 0})
	if got := readRestoreSlots(); len(got) != 2 || got[0] != 1 || got[1] != 3 {
		t.Fatalf("restore slots = %#v", got)
	}
}

func TestWriteSharedStateMergesWithoutClobbering(t *testing.T) {
	prevIso := isolatedMode
	isolatedMode = true
	t.Cleanup(func() { isolatedMode = prevIso })
	dir := t.TempDir()
	t.Setenv("APPDATA", dir)
	path := filepath.Join(dir, "dafeiyu-state.json")
	if err := os.WriteFile(path, []byte(`{"lang":"zh","scale":0.85}`), 0o644); err != nil {
		t.Fatal(err)
	}

	a := &App{statePath: path}
	b := &App{statePath: path}
	a.lastShared = map[string]string{"lang": `"zh"`, "scale": "0.85"}
	b.lastShared = map[string]string{"lang": `"zh"`, "scale": "0.85"}

	if err := a.writeSharedState(map[string]interface{}{"lang": "en", "scale": 0.85}); err != nil {
		t.Fatal(err)
	}
	if err := b.writeSharedState(map[string]interface{}{"lang": "zh", "scale": 1.1}); err != nil {
		t.Fatal(err)
	}

	var got map[string]interface{}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if got["lang"] != "en" {
		t.Fatalf("language change was lost: %#v", got)
	}
	if got["scale"] != 1.1 {
		t.Fatalf("scale change was lost: %#v", got)
	}
}

func TestLoadStateMigratesRuntimeFieldsIntoInstanceFile(t *testing.T) {
	prevIso := isolatedMode
	isolatedMode = true
	t.Cleanup(func() { isolatedMode = prevIso })
	dir := t.TempDir()
	t.Setenv("APPDATA", dir)

	a := &App{words: NewWordsFilter(nil)}
	path := a.stateFilePath()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	legacy := `{"schemaVersion":2,"lang":"zh","scale":0.9,"satiety":33,"mood":44,"character":"gpt","pos":{"x":10,"y":20}}`
	if err := os.WriteFile(path, []byte(legacy), 0o644); err != nil {
		t.Fatal(err)
	}

	a.loadState()
	a.saveStateNow()

	inst := filepath.Join(instancesDir(), "1", "dafeiyu-state.json")
	raw, err := os.ReadFile(inst)
	if err != nil {
		t.Fatalf("instance state not created: %v", err)
	}
	var runtime map[string]interface{}
	if err := json.Unmarshal(raw, &runtime); err != nil {
		t.Fatal(err)
	}
	if runtime["character"] != "gpt" || runtime["satiety"] != 33.0 {
		t.Fatalf("runtime fields not migrated: %#v", runtime)
	}

	raw, err = os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var shared map[string]interface{}
	if err := json.Unmarshal(raw, &shared); err != nil {
		t.Fatal(err)
	}
	if _, ok := shared["character"]; ok {
		t.Fatalf("shared state should no longer carry character: %#v", shared)
	}
	if shared["scale"] != 0.9 {
		t.Fatalf("shared scale lost: %#v", shared)
	}
	if _, err := filepath.Glob(path + ".bak-*"); err != nil {
		t.Fatalf("backup check failed: %v", err)
	}
}

func TestReloadSharedPicksUpOtherInstanceChanges(t *testing.T) {
	prevIso := isolatedMode
	isolatedMode = true
	t.Cleanup(func() { isolatedMode = prevIso })
	dir := t.TempDir()
	t.Setenv("APPDATA", dir)
	path := filepath.Join(dir, "dafeiyu-state.json")
	if err := os.WriteFile(path, []byte(`{"lang":"ja","scale":1.2}`), 0o644); err != nil {
		t.Fatal(err)
	}
	a := &App{state: defaultState(), statePath: path}
	a.reloadShared()
	if a.state["lang"] != "ja" || a.state["scale"] != 1.2 {
		t.Fatalf("shared reload did not apply: %#v", a.state)
	}
	// 运行时字段不受共享文件影响
	a.state["satiety"] = 55.0
	if err := os.WriteFile(path, []byte(`{"lang":"en","scale":1.2,"satiety":1}`), 0o644); err != nil {
		t.Fatal(err)
	}
	a.reloadShared()
	if a.state["satiety"] != 55.0 {
		t.Fatalf("reload overwrote runtime field: %#v", a.state["satiety"])
	}
}

func TestLockNamedAcrossGoroutinesDoesNotWedge(t *testing.T) {
	name := `Global\dafeiyu-lock-test-` + strconv.FormatInt(time.Now().UnixNano(), 10)
	done := make(chan struct{})
	go func() {
		defer close(done)
		var wg sync.WaitGroup
		for i := 0; i < 32; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for j := 0; j < 50; j++ {
					unlock := lockNamed(name)
					runtime.Gosched()
					unlock()
				}
			}()
		}
		wg.Wait()
	}()
	select {
	case <-done:
	case <-time.After(30 * time.Second):
		t.Fatal("lockNamed wedged: mutex ownership lost across OS threads")
	}
}

func TestRestartSnapshotKeepsAllSlotsThroughQuit(t *testing.T) {
	prevIso := isolatedMode
	isolatedMode = true
	t.Cleanup(func() { isolatedMode = prevIso })
	t.Setenv("APPDATA", t.TempDir())

	prevSlot := instanceSlot
	t.Cleanup(func() { instanceSlot = prevSlot })

	writeRestoreSlots([]int{1, 3, 4})
	snapshotRestoreForRestart()
	rf := readRestoreState()
	if !rf.PendingRestart {
		t.Fatal("snapshot should mark pendingRestart")
	}
	if len(rf.Slots) != 3 {
		t.Fatalf("snapshot slots = %#v", rf.Slots)
	}

	// 每个实例退出时都不能删自己的槽位
	for _, s := range []int{4, 3} {
		instanceSlot = s
		removeRestoreSlot()
		if got := readRestoreSlots(); len(got) != 3 {
			t.Fatalf("slot %d quit dropped slots: %#v", s, got)
		}
	}
	// 启动期间的新实例也不该改写快照
	instanceSlot = 5
	addRestoreSlot()
	if got := readRestoreSlots(); len(got) != 3 {
		t.Fatalf("addRestoreSlot clobbered snapshot: %#v", got)
	}

	// 恢复完成后清除标记，随后的正常退出才生效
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

func TestRestoreSlotsKeepPendingFlag(t *testing.T) {
	prevIso := isolatedMode
	isolatedMode = true
	t.Cleanup(func() { isolatedMode = prevIso })
	t.Setenv("APPDATA", t.TempDir())

	writeRestoreState(restoreFile{Slots: []int{2, 2, 1}, PendingRestart: true})
	rf := readRestoreState()
	if !rf.PendingRestart || len(rf.Slots) != 2 || rf.Slots[0] != 1 || rf.Slots[1] != 2 {
		t.Fatalf("state round trip = %#v", rf)
	}
}

func TestApplyLedgerUpdateIgnoresLeader(t *testing.T) {
	prevLead := instanceIsLeader
	instanceIsLeader = true
	t.Cleanup(func() { instanceIsLeader = prevLead })

	// 主实例调用应直接返回，不读缓存、不发事件
	a := &App{state: map[string]interface{}{"ledger": true, "ledgerSource": "deepseek"}}
	a.applyLedgerUpdate() // 只要不 panic、不阻塞即可
}

func TestLedgerSnapshotHonorsLedgerOff(t *testing.T) {
	a := &App{state: map[string]interface{}{"ledger": false}}
	if got := a.ledgerSnapshot(); got != nil {
		t.Fatalf("ledger off snapshot should be nil, got %#v", got)
	}
	a.state["ledger"] = true
	a.state["ledger"] = true
	if got := a.ledgerSnapshot(); got != nil {
		t.Fatalf("empty ledger snapshot should be nil, got %#v", got)
	}
}
