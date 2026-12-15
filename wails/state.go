package main

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	goruntime "runtime"
	"strings"
	"time"
)

func defaultState() map[string]interface{} {
	return map[string]interface{}{
		"satiety":           78,
		"mood":              82,
		"pos":               nil,
		"awake":             true,
		"scale":             0.85,
		"dock":              "roam",
		"pomoMin":           25,
		"pomoAnimSec":       5,
		"ledger":            true,
		"autoStart":         false,
		"safeResume":        true,
		"fullscreenHide":    true,
		"memeOrder":         "queue",
		"powerSave":         "auto",
		"launchApp":         "",
		"character":         "v1",
		"fontFamily":        "soft",
		"fontSize":          1,
		"fontWeight":        400,
		"sfx":               "default",
		"autoActionSec":     40,
		"onlyPrimarySound":  false,
		"multiWarnOff":      false,
		"ledgerSource":      "deepseek",
		"autoUpdate":        false,
		"includePrerelease": false,
		"customQuips":       []interface{}{},
		"useCustomQuips":    true,
		"pinnedActions":     map[string]interface{}{},
		"deepseekKey":       "",
		"apiKeys":           map[string]interface{}{},
		"lastUpdateCheck":   0,
		"pomoHistory":       []interface{}{},
		"schemaVersion":     currentStateSchema,
		"lang":              systemUILang(),
		"monitor":           "",
		"lowPower":          false,
		"firstMetDay":       "",
		"lastVisitDay":      "",
		"streakDays":        0,
		"lastGreetDay":      "",
		"lastFestivalDay":   "",
	}
}

func (a *App) stateFilePath() string {
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		dir = os.Getenv("APPDATA")
	}
	return filepath.Join(dir, appDataDirName(), "dafeiyu-state.json")
}

func (a *App) loadState() {
	p := a.stateFilePath()
	if _, err := os.Stat(p); os.IsNotExist(err) && !isLite() && !isolatedMode {
		legacy := filepath.Join(filepath.Dir(p), "..", "dafeiyu-desktop-pet-qoder", "dafeiyu-state.json")
		legacy = filepath.Clean(legacy)
		if _, err := os.Stat(legacy); err == nil {
			_ = os.MkdirAll(filepath.Dir(p), 0755)
			_ = os.WriteFile(p, mustRead(legacy), 0644)
		}
	}
	st := defaultState()
	// 没有状态文件 = 新安装，直接用当前 schema；读到旧文件再按文件里的版本迁移
	rawVersion := currentStateSchema
	if b, err := os.ReadFile(p); err == nil {
		var loaded map[string]interface{}
		if json.Unmarshal(b, &loaded) == nil {
			for k, v := range loaded {
				st[k] = v
			}
			if v, ok := loaded["schemaVersion"]; ok {
				rawVersion = int(numOr(v, currentStateSchema))
				if rawVersion <= 0 {
					rawVersion = 1
				}
			} else {
				rawVersion = 1 // 1.5.x 及更早：扁平状态，没有 schemaVersion
			}
		} else {
			backupCorruptStateFile(p)
		}
	} else if !os.IsNotExist(err) {
		backupCorruptStateFile(p)
	}
	st["schemaVersion"] = rawVersion
	changed := migrateState(st)
	if _, ok := st["customLedger"]; ok {
		delete(st, "customLedger")
		changed = true
	}
	if keys, ok := st["apiKeys"].(map[string]interface{}); ok {
		if _, ok := keys["custom"]; ok {
			delete(keys, "custom")
			changed = true
		}
	}
	// 旧形象 id
	switch st["character"] {
	case "whale1", "whale2":
		st["character"] = "v1"
	}
	if !validChar(str(st["character"], "v1")) {
		st["character"] = "v1"
	}
	// 自定义文字启动时二次过滤
	lines := toStrings(st["customQuips"])
	if cleaned, err := a.words.Sanitize(lines); err == nil {
		st["customQuips"] = cleaned
	} else {
		st["customQuips"] = []interface{}{}
	}
	if _, ok := st["useCustomQuips"].(bool); !ok {
		st["useCustomQuips"] = true
	}
	// 多开：根文件只保留共享设置，运行时字段迁到 instances/<slot>/。
	baseline := map[string]interface{}{}
	if b, err := os.ReadFile(p); err == nil {
		_ = json.Unmarshal(b, &baseline)
	}
	splitRun := false
	if _, err := os.Stat(instancesDir()); os.IsNotExist(err) {
		a.splitLegacyState(p, st)
		splitRun = true
	} else {
		a.applyInstanceState(st)
	}
	a.lastShared = canonicalState(baseline)
	a.mu.Lock()
	a.state = st
	a.statePath = p
	a.instancePath = a.instanceStatePath()
	a.stateDirty = splitRun
	a.mu.Unlock()
	a.setUILang(strv(st["lang"], "zh"))

	a.migrateApiKeysEncryption()
	if changed || splitRun {
		a.saveState()
	}
}

func backupCorruptStateFile(p string) {
	pattern := filepath.Base(p) + ".corrupt-" + time.Now().Format("20060102-150405.000000000") + "-*"
	placeholder, err := os.CreateTemp(filepath.Dir(p), pattern)
	if err != nil {
		return
	}
	backup := placeholder.Name()
	// 先占用唯一名字，避免覆盖旧备份；关闭后 Windows 才能 rename 替换这个占位文件。
	if err := placeholder.Close(); err != nil {
		_ = os.Remove(backup)
		return
	}
	if err := os.Rename(p, backup); err != nil {
		_ = os.Remove(backup)
	}
}

func mustRead(p string) []byte {
	b, _ := os.ReadFile(p)
	return b
}

func toStrings(v interface{}) []string {
	switch x := v.(type) {
	case []string:
		return x
	case []interface{}:
		out := make([]string, 0, len(x))
		for _, e := range x {
			if s, ok := e.(string); ok {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}

func (a *App) saveStateNow() {
	a.stateSaveMu.Lock()
	defer a.stateSaveMu.Unlock()

	a.mu.Lock()
	if a.state == nil {
		a.mu.Unlock()
		return
	}
	if a.statePath == "" && a.instancePath == "" {
		// 没有可写路径（例如故障注入测试）：保持 dirty，交给下一轮重试。
		a.mu.Unlock()
		return
	}
	// 先清 dirty 再序列化：序列化期间的新改动会在解锁后重新标脏，不会被这次写入吞掉
	a.stateDirty = false
	runtimeBytes, errRuntime := json.MarshalIndent(splitRuntimeState(a.state), "", "  ")
	sharedBytes, errShared := json.Marshal(splitSharedState(a.state))
	instPath := a.runtimeStatePath()
	a.mu.Unlock()
	if errRuntime != nil || errShared != nil {
		a.markStateDirty()
		return
	}
	ok := true
	if err := writeFileAtomic(instPath, runtimeBytes); err != nil {
		crashLog("state-instance", err.Error())
		ok = false
	}
	var shared map[string]interface{}
	if err := json.Unmarshal(sharedBytes, &shared); err != nil {
		ok = false
	} else if err := a.writeSharedState(shared); err != nil {
		crashLog("state-shared", err.Error())
		ok = false
	}
	if !ok {
		a.markStateDirty()
	}
}

// 状态文件很小，但自动衰减的数值（饱食度 / 心情 / 位置）每 30 秒变一次，
// 没必要每次都落盘。标记 dirty，由 stateSaveLoop 每分钟合并写入一次；
// 设置、喂饭、退出等用户操作仍然走 saveState() 立即保存。
func (a *App) markStateDirty() {
	a.mu.Lock()
	a.stateDirty = true
	a.mu.Unlock()
}

func (a *App) flushStateIfDirty() {
	a.mu.Lock()
	dirty := a.stateDirty
	a.mu.Unlock()
	if dirty {
		a.saveStateNow()
	}
}

func (a *App) stateSaveLoop() {
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	for range t.C {
		a.mu.Lock()
		quitting := a.quitting
		a.mu.Unlock()
		if quitting {
			return
		}
		a.flushStateIfDirty()
	}
}

func (a *App) saveState() { a.saveStateNow() }

func (a *App) petStatus() map[string]interface{} {
	a.mu.Lock()
	s := a.state
	settings := map[string]interface{}{
		"scale":             a.scaleLocked(),
		"dock":              dockLocked(s),
		"pomoMin":           a.pomoMinutesLocked(),
		"pomoAnimSec":       a.pomoAnimSecLocked(),
		"ledger":            a.ledgerOnLocked(),
		"autoStart":         boolv(s["autoStart"], false),
		"safeResume":        boolv(s["safeResume"], true),
		"launchApp":         str(s["launchApp"], ""),
		"character":         a.charIDLocked(),
		"lang":              normalizeLang(strv(s["lang"], "zh")),
		"fontFamily":        a.fontFamilyLocked(s),
		"fontSize":          clampF(numOr(s["fontSize"], 1), 0.8, 1.4),
		"fontWeight":        fontWeightOf(s["fontWeight"]),
		"sfx":               sfxLocked(s),
		"autoActionSec":     a.autoActionSecLocked(),
		"ledgerSource":      ledgerSourceLocked(s),
		"autoUpdate":        boolv(s["autoUpdate"], false),
		"includePrerelease": boolv(s["includePrerelease"], false),
		"fullscreenHide":    boolv(s["fullscreenHide"], true),
		"memeOrder":         strv(s["memeOrder"], "queue"),
		"powerSave":         normalizePowerSave(strv(s["powerSave"], "auto")),
		"customQuips":       toStrings(s["customQuips"]),
		"useCustomQuips":    boolv(s["useCustomQuips"], true),
		"pinnedActions":     pinnedActionsOf(s),
		"onlyPrimarySound":  boolv(s["onlyPrimarySound"], false),
		"multiWarnOff":      boolv(s["multiWarnOff"], false),
		"lowPower":          boolv(s["lowPower"], false),
	}
	sati := numOr(s["satiety"], 78)
	mood := numOr(s["mood"], 82)
	awake := boolv(s["awake"], true)
	pos := s["pos"]
	ledgerOn := a.ledgerOnLocked()
	ledger := a.ledger
	a.mu.Unlock()

	pomoRunning, pomoRemain := a.pomoStatus()
	if ledgerOn && ledger == nil {
		a.scheduleBootUsage()
	}
	var ledgerOut interface{}
	if ledgerOn {
		ledgerOut = ledger
	}
	return map[string]interface{}{
		"satiety": int(mathRound(sati)),
		"mood":    int(mathRound(mood)),
		"awake":   awake,
		"pomodoro": map[string]interface{}{
			"running":   pomoRunning,
			"remaining": pomoRemain,
		},
		"pos":       pos,
		"settings":  settings,
		"power":     a.PowerStatus(),
		"version":   Version,
		"appName":   appName(),
		"variant":   Variant,
		"platform":  goruntime.GOOS,
		"macAlpha":  macAlphaList(),
		"instance":  a.InstanceInfo(),
		"apiKeys":   a.apiKeysConfigured(),
		"ledger":    ledgerOut,
		"companion": a.companionSnapshot(),
	}
}

// macAlphaList 返回 macOS 专用透明素材（HEVC-with-Alpha .mov）覆盖的动画名列表。
// WKWebView 不支持 VP9 WebM 的 alpha 通道（透明区渲染成黑底），macOS 构建时由 CI
// 用 tools/pipeline/encode_hevc_alpha.sh 另转一份 .mov 放进 assets/anims-mac/，
// 并写一份 manifest.json；这里读出来告诉前端哪些动作可以直接用 .mov。
func macAlphaList() []string {
	b, err := readAsset("assets/anims-mac/manifest.json")
	if err != nil {
		return nil
	}
	var names []string
	if json.Unmarshal(b, &names) != nil {
		return nil
	}
	return names
}

// 内置字体名或 custom:<文件名>；自定义字体文件被删掉时回落到默认软糖体。
func (a *App) fontFamilyLocked(s map[string]interface{}) string {
	v := strv(s["fontFamily"], "soft")
	if a.validFontFamily(v) {
		return v
	}
	return "soft"
}

// 只有常规（400）和加粗（700）两档；中间值就近归档
func fontWeightOf(v interface{}) float64 {
	if numOr(v, 400) >= 550 {
		return 700
	}
	return 400
}

func numOr(v interface{}, def float64) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case int:
		return float64(n)
	case json.Number:
		if f, err := n.Float64(); err == nil {
			return f
		}
	}
	return def
}

func pinnedActionsOf(s map[string]interface{}) map[string]interface{} {
	out := map[string]interface{}{}
	m, _ := s["pinnedActions"].(map[string]interface{})
	for charID, v := range m {
		if !validChar(charID) {
			continue
		}
		list := make([]interface{}, 0, 10)
		seen := map[string]bool{}
		for _, name := range toStrings(v) {
			name = strings.TrimSpace(name)
			if name == "" || len([]rune(name)) > 120 || seen[name] {
				continue
			}
			seen[name] = true
			list = append(list, name)
			if len(list) >= 10 {
				break
			}
		}
		if len(list) > 0 {
			out[charID] = list
		}
	}
	return out
}

func (a *App) scaleLocked() float64 { return clampF(numOr(a.state["scale"], 0.85), 0.6, 1.6) }
func (a *App) ledgerOnLocked() bool { return boolv(a.state["ledger"], true) }
func (a *App) pomoMinutesLocked() int {
	n := int(numOr(a.state["pomoMin"], 25))
	if n < 5 {
		n = 5
	}
	if n > 120 {
		n = 120
	}
	return n
}
func (a *App) pomoAnimSecLocked() int {
	n := int(numOr(a.state["pomoAnimSec"], 5))
	if n < 5 {
		n = 5
	}
	if n > 120 {
		n = 120
	}
	return n
}
func (a *App) autoActionSecLocked() int {
	n := int(numOr(a.state["autoActionSec"], 40))
	if n < 5 {
		n = 5
	}
	if n > 300 {
		n = 300
	}
	return n
}
func (a *App) charIDLocked() string {
	v := str(a.state["character"], "v1")
	if v == "whale1" || v == "whale2" || !validChar(v) {
		return "v1"
	}
	return v
}
func dockLocked(s map[string]interface{}) string {
	d := str(s["dock"], "roam")
	if d == "corner" || d == "fixed" {
		return d
	}
	return "roam"
}
func sfxLocked(s map[string]interface{}) string {
	v := str(s["sfx"], "default")
	if v == "whale" || v == "off" {
		return v
	}
	return "default"
}
func ledgerSourceLocked(s map[string]interface{}) string {
	if v := str(s["ledgerSource"], ""); apiProviders[v].label != "" {
		return v
	}
	return "deepseek"
}

// ---------------- API Key 存取（Windows DPAPI） ----------------

func (a *App) migrateApiKeysEncryption() {
	a.mu.Lock()
	changed := false
	keys, _ := a.state["apiKeys"].(map[string]interface{})
	if keys == nil {
		keys = map[string]interface{}{}
		a.state["apiKeys"] = keys
	}
	if legacy := str(a.state["deepseekKey"], ""); legacy != "" {
		if _, ok := keys["deepseek"]; !ok {
			keys["deepseek"] = a.encryptKey(legacy)
			a.state["deepseekKey"] = ""
			changed = true
		}
	}
	for k, v := range keys {
		if s, ok := v.(string); ok && s != "" && !strings.HasPrefix(s, "enc:") && !strings.HasPrefix(s, "plain:") {
			keys[k] = a.encryptKey(s)
			changed = true
		}
	}
	// 豆包来源已移除，旧版本存下的 AK/SK 不再使用
	if _, ok := keys["doubao"]; ok {
		delete(keys, "doubao")
		changed = true
	}
	a.mu.Unlock()
	if changed {
		a.saveState()
	}
}

func (a *App) encryptKey(key string) string {
	if b, err := dpapiProtect([]byte(key)); err == nil {
		return "enc:" + base64.StdEncoding.EncodeToString(b)
	}
	return "plain:" + key
}

func (a *App) decryptKey(stored string) string {
	if stored == "" {
		return ""
	}
	if strings.HasPrefix(stored, "enc:") {
		b, err := base64.StdEncoding.DecodeString(stored[4:])
		if err != nil {
			return ""
		}
		plain, err := dpapiUnprotect(b)
		if err != nil {
			return ""
		}
		return strings.TrimSpace(string(plain))
	}
	if strings.HasPrefix(stored, "plain:") {
		return strings.TrimSpace(stored[6:])
	}
	return strings.TrimSpace(stored)
}

func (a *App) apiKeyAndSource(provider string) (string, string) {
	a.mu.Lock()
	keys, _ := a.state["apiKeys"].(map[string]interface{})
	stored, _ := keys[provider].(string)
	legacy := ""
	if provider == "deepseek" {
		legacy = str(a.state["deepseekKey"], "")
	}
	a.mu.Unlock()
	if saved := a.decryptKey(stored); saved != "" {
		return saved, "saved"
	}
	if legacy != "" {
		return strings.TrimSpace(legacy), "legacy"
	}
	if def, ok := apiProviders[provider]; ok && def.env != "" {
		if v := strings.TrimSpace(os.Getenv(def.env)); v != "" {
			return v, "env"
		}
	}
	return "", ""
}

func (a *App) apiKey(provider string) string {
	key, _ := a.apiKeyAndSource(provider)
	return key
}

func (a *App) apiKeysConfigured() map[string]bool {
	out := map[string]bool{}
	for id := range apiProviders {
		out[id] = a.apiKey(id) != ""
	}
	return out
}

func (a *App) KeyInfo(provider string) map[string]interface{} {
	def, ok := apiProviders[provider]
	if !ok {
		def = apiProviders["deepseek"]
		provider = "deepseek"
	}
	return map[string]interface{}{
		"provider": provider,
		"label":    def.label,
		"hint":     keyHint(provider),
		"hasKey":   a.apiKey(provider) != "",
	}
}

func (a *App) KeySave(provider, key string) map[string]interface{} {
	if _, ok := apiProviders[provider]; !ok {
		return map[string]interface{}{"ok": false, "error": "未知的平台"}
	}
	k := strings.TrimSpace(key)
	if len([]rune(k)) < 8 {
		return map[string]interface{}{"ok": false, "error": "Key 太短，看起来不像有效的 API Key"}
	}
	a.mu.Lock()
	keys, _ := a.state["apiKeys"].(map[string]interface{})
	if keys == nil {
		keys = map[string]interface{}{}
		a.state["apiKeys"] = keys
	}
	keys[provider] = a.encryptKey(k)
	if provider == "deepseek" {
		a.state["deepseekKey"] = ""
	}
	src := ledgerSourceLocked(a.state)
	a.mu.Unlock()
	a.saveState()
	broadcast("reload-shared")
	if src == provider && a.ledgerOn() {
		// 换了 Key 必须强制重拉：45 秒缓存内原本不会刷新，气泡会继续显示旧的“未授权/未配置”。
		go a.refreshUsageForce(true)
	}
	a.emit("keys-updated", a.apiKeysConfigured())
	return map[string]interface{}{"ok": true}
}

func (a *App) KeyClear(provider string) map[string]interface{} {
	a.mu.Lock()
	if keys, ok := a.state["apiKeys"].(map[string]interface{}); ok {
		delete(keys, provider)
	}
	if provider == "deepseek" {
		a.state["deepseekKey"] = ""
	}
	src := ledgerSourceLocked(a.state)
	a.mu.Unlock()
	a.saveState()
	broadcast("reload-shared")
	if src == provider && a.ledgerOn() {
		go a.refreshUsageForce(true)
	}
	a.emit("keys-updated", a.apiKeysConfigured())
	return map[string]interface{}{"ok": true}
}

// ---------------- 定时器/小工具 ----------------

func (a *App) pomoStatus() (bool, int64) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.pomo.running {
		return false, 0
	}
	left := time.Until(a.pomo.endsAt)
	if left < 0 {
		left = 0
	}
	return true, left.Milliseconds()
}
