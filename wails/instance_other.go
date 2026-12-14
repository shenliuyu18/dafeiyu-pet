//go:build !windows

package main

// 非 Windows 的多开与进程间通信（Linux / macOS）。
// 与 Windows 版保持同一套语义：最多 16 只、槽位文件锁、本机回环 HTTP + token、
// 主实例（启动最早）负责托盘与更新；共享设置改动后广播给其它宠物。

import (
	"bytes"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"strings"
	"sync"
	"syscall"
	"time"
)

type instanceEndpoint struct {
	Slot      int    `json:"slot"`
	PID       int    `json:"pid"`
	Port      int    `json:"port"`
	Token     string `json:"token"`
	StartedAt int64  `json:"startedAt"`
}

var (
	instanceToken string
	instancePort  int
)

func endpointPath(slot int) string {
	return filepath.Join(instancesDir(), fmt.Sprintf("slot-%d.json", slot))
}

func writeEndpoint(ep instanceEndpoint) error {
	if err := os.MkdirAll(instancesDir(), 0o755); err != nil {
		return err
	}
	b, err := json.Marshal(ep)
	if err != nil {
		return err
	}
	return os.WriteFile(endpointPath(ep.Slot), b, 0o600)
}

func readEndpoint(slot int) (instanceEndpoint, bool) {
	var ep instanceEndpoint
	b, err := os.ReadFile(endpointPath(slot))
	if err != nil {
		return ep, false
	}
	if json.Unmarshal(b, &ep) != nil || ep.Port <= 0 || ep.Token == "" {
		return instanceEndpoint{}, false
	}
	return ep, true
}

func removeEndpoint(slot int) { _ = os.Remove(endpointPath(slot)) }

func cleanStaleEndpoints() {
	for s := 1; s <= maxInstances; s++ {
		if _, ok := readEndpoint(s); !ok {
			continue
		}
		if !slotAlive(s) {
			removeEndpoint(s)
		}
	}
}

// slotAlive：锁文件被占用即视为实例存活（本进程持有的槽位同样视为存活）。
func slotAlive(slot int) bool {
	f, ok := tryLockSlotFile(slot)
	if ok {
		_ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
		_ = f.Close()
		return false
	}
	return true
}

func aliveSlots() []int {
	var out []int
	for s := 1; s <= maxInstances; s++ {
		if slotAlive(s) {
			out = append(out, s)
		}
	}
	return out
}

// leaderSlot 取「启动最早」的存活实例，避免后启动的 1 号槽抢走托盘。
func leaderSlot() int {
	best, bestAt := 0, int64(1<<62)
	for _, s := range aliveSlots() {
		at := int64(1 << 62)
		if ep, ok := readEndpoint(s); ok && ep.StartedAt > 0 {
			at = ep.StartedAt
		}
		if s == instanceSlot {
			// 自己的 endpoint 可能还没写，退化为用进程启动时间
		}
		if at < bestAt {
			best, bestAt = s, at
		}
	}
	if best == 0 {
		slots := aliveSlots()
		if len(slots) > 0 {
			return slots[0]
		}
		return 0
	}
	return best
}

func newToken() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%d-%d", os.Getpid(), time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}

func callInstance(slot int, cmd string, body []byte) ([]byte, error) {
	if !slotAlive(slot) {
		removeEndpoint(slot)
		return nil, fmt.Errorf("instance %d not running", slot)
	}
	ep, ok := readEndpoint(slot)
	if !ok {
		return nil, fmt.Errorf("instance %d not reachable", slot)
	}
	client := &http.Client{Timeout: 3 * time.Second}
	req, err := http.NewRequest(http.MethodPost, fmt.Sprintf("http://127.0.0.1:%d/%s", ep.Port, cmd), nil)
	if err != nil {
		return nil, err
	}
	if len(body) > 0 {
		req.Body = io.NopCloser(bytes.NewReader(body))
		req.ContentLength = int64(len(body))
	}
	req.Header.Set("X-Pet-Token", ep.Token)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(io.LimitReader(resp.Body, 1<<20))
}

func broadcastTo(slots []int, self int, cmd string, call func(int, string, []byte) ([]byte, error)) {
	var wg sync.WaitGroup
	for _, slot := range slots {
		if slot == self {
			continue
		}
		wg.Add(1)
		go func(slot int) {
			defer wg.Done()
			_, _ = call(slot, cmd, nil)
		}(slot)
	}
	wg.Wait()
}

func broadcast(cmd string) { broadcastTo(aliveSlots(), instanceSlot, cmd, callInstance) }

func activateLeader() {
	if s := leaderSlot(); s > 0 && s != instanceSlot {
		_, _ = callInstance(s, "show", nil)
	}
}

func startInstanceIPC(a *App) {
	cleanStaleEndpoints()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		crashLog("ipc", err.Error())
		return
	}
	instanceToken = newToken()
	instancePort = ln.Addr().(*net.TCPAddr).Port
	if err := writeEndpoint(instanceEndpoint{
		Slot: instanceSlot, PID: os.Getpid(), Port: instancePort,
		Token: instanceToken, StartedAt: time.Now().UnixMilli(),
	}); err != nil {
		crashLog("ipc-endpoint", err.Error())
	}

	mux := http.NewServeMux()
	authed := func(h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			got := r.Header.Get("X-Pet-Token")
			if subtle.ConstantTimeCompare([]byte(got), []byte(instanceToken)) != 1 {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
			h(w, r)
		}
	}
	mux.HandleFunc("/ping", authed(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"slot": instanceSlot, "primary": instanceIsLeader, "pid": os.Getpid(),
		})
	}))
	mux.HandleFunc("/show", authed(func(w http.ResponseWriter, r *http.Request) {
		a.showInactive()
		_, _ = w.Write([]byte("ok"))
	}))
	mux.HandleFunc("/hide", authed(func(w http.ResponseWriter, r *http.Request) {
		a.hideWindow()
		_, _ = w.Write([]byte("ok"))
	}))
	mux.HandleFunc("/toggle", authed(func(w http.ResponseWriter, r *http.Request) {
		a.toggleVisible()
		_, _ = w.Write([]byte("ok"))
	}))
	mux.HandleFunc("/quit", authed(func(w http.ResponseWriter, r *http.Request) {
		go a.Quit()
		_, _ = w.Write([]byte("ok"))
	}))
	mux.HandleFunc("/refresh", authed(func(w http.ResponseWriter, r *http.Request) {
		go a.refreshUsageForce(true)
		_, _ = w.Write([]byte("ok"))
	}))
	mux.HandleFunc("/ledger-updated", authed(func(w http.ResponseWriter, r *http.Request) {
		a.applyLedgerUpdate()
		_, _ = w.Write([]byte("ok"))
	}))
	mux.HandleFunc("/notify", authed(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(io.LimitReader(r.Body, 8<<10))
		var msg struct {
			Title string `json:"title"`
			Text  string `json:"text"`
		}
		_ = json.Unmarshal(b, &msg)
		a.balloon("question", msg.Title, msg.Text)
		_, _ = w.Write([]byte("ok"))
	}))
	mux.HandleFunc("/reload-shared", authed(func(w http.ResponseWriter, r *http.Request) {
		a.reloadShared()
		_, _ = w.Write([]byte("ok"))
	}))
	mux.HandleFunc("/reload-characters", authed(func(w http.ResponseWriter, r *http.Request) {
		a.emit("characters-updated", nil)
		_, _ = w.Write([]byte("ok"))
	}))
	mux.HandleFunc("/update-info", authed(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(a.updateInfo())
	}))
	go func() {
		if err := http.Serve(ln, mux); err != nil {
			crashLog("ipc-serve", err.Error())
		}
	}()
}

// 再养一只：AppImage 场景下 os.Executable 指向临时挂载目录，必须用原始 AppImage 路径。
func (a *App) SpawnInstance() map[string]interface{} {
	count := instanceCount()
	if count >= maxInstances {
		return map[string]interface{}{"ok": false, "code": "LIMIT", "error": t3("最多只能同时养 16 只", "At most 16 pets at once", "同時に飼えるのは最大16匹です")}
	}
	if count >= warnInstances && !a.getBool("multiWarnOff", false) {
		if !confirmBox(fmt.Sprintf(t3(
			"现在已经有 %d 只桌宠，每只约占用 290 MB 内存、漫游时约 23%% 单核。确定再养一只吗？（可在 设置 → 多开 里关闭此提醒）",
			"There are already %d pets running, about 290 MB and ~23%% of one core each while roaming. Add another one? (Turn this prompt off in Settings → Multiple pets.)",
			"すでに %d 匹のペットがいます（1匹あたり約290MB、散歩中はCPU1コアの約23%%）。もう1匹追加しますか？（設定 → 複数ペット でこの確認をオフにできます）"), count)) {
			return map[string]interface{}{"ok": false, "code": "CANCEL"}
		}
	}
	exe := strings.TrimSpace(os.Getenv("APPIMAGE"))
	if exe == "" {
		var err error
		exe, err = os.Executable()
		if err != nil {
			crashLog("spawn", err.Error())
			return map[string]interface{}{"ok": false, "code": "SPAWN", "error": t3("无法启动新的桌宠", "Could not start a new pet", "新しいペットを起動できません")}
		}
	}
	cmd := exec.Command(exe, instanceLaunchArgs("--no-confirm")...)
	if goruntime.GOOS != "darwin" {
		cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	}
	if err := cmd.Start(); err != nil {
		crashLog("spawn", err.Error())
		return map[string]interface{}{"ok": false, "code": "SPAWN", "error": t3("无法启动新的桌宠", "Could not start a new pet", "新しいペットを起動できません")}
	}
	_ = cmd.Process.Release()
	return map[string]interface{}{"ok": true}
}

func (a *App) QuitAll() {
	go func() {
		broadcast("quit")
		time.Sleep(400 * time.Millisecond)
		a.Quit()
	}()
}

func (a *App) InstanceInfo() map[string]interface{} {
	leader := leaderSlot()
	return map[string]interface{}{
		"slot":       instanceSlot,
		"leader":     leader == instanceSlot,
		"count":      instanceCount(),
		"max":        maxInstances,
		"leaderSlot": leader,
	}
}
