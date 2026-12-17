package main

import "time"

// 全屏避让的平台无关部分：探测结果类型与诊断日志格式。
// 平台实现分别是 fullscreen_windows.go / fullscreen_darwin.go / fullscreen_linux.go。

type fullscreenProbe struct {
	active  bool
	signal  string // 这次判定依据（各平台给出自己的名字）
	quns    uint32 // 仅 Windows 使用
	hasQuns bool   // 仅 Windows 使用
	class   string
	rect    string
}

func (a *App) fullscreenEnabled() bool {
	return a.getBool("fullscreenHide", true)
}

func fsDecisionName(d fullscreenDecision) string {
	switch d {
	case fsDecisionHide:
		return "hide"
	case fsDecisionRestore:
		return "restore"
	}
	return "none"
}

func fsLogEntry(now time.Time, p fullscreenProbe, d fullscreenDecision, note string, petHidden, fsHidden bool) map[string]interface{} {
	quns := interface{}(nil)
	if p.hasQuns {
		quns = p.quns
	}
	action := fsDecisionName(d)
	if note != "" {
		action = note
	}
	return map[string]interface{}{
		"t":         now.Format("15:04:05"),
		"active":    p.active,
		"signal":    p.signal,
		"quns":      quns,
		"class":     p.class,
		"rect":      p.rect,
		"action":    action,
		"petHidden": petHidden,
		"fsHidden":  fsHidden,
	}
}

// appendFSLocked 追加一条判定记录，只保留最近 fullscreenLogLimit 条。
func (a *App) appendFSLocked(entry map[string]interface{}) {
	a.fsLast = boolv(entry["active"], false)
	a.fsHasLast = true
	a.fsLog = append(a.fsLog, entry)
	if len(a.fsLog) > fullscreenLogLimit {
		a.fsLog = a.fsLog[len(a.fsLog)-fullscreenLogLimit:]
	}
}
