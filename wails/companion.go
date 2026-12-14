package main

import (
	"os"
	"syscall"
	"time"
)

// 陪伴天数与连续陪伴：记录第一次相遇的日期、最近来访日期与连续天数，
// 用于在「关于」页与每日首次互动时问候「我们一起的第 N 天」。

const companionDayLayout = "2006-01-02"

// localDay 把时间转成本地时区的日期字符串（YYYY-MM-DD）。
func localDay(t time.Time) string { return t.In(time.Local).Format(companionDayLayout) }

// daysBetween 计算两个 YYYY-MM-DD 相差的天数（b - a）；解析失败返回 0。
func daysBetween(a, b string) int {
	ta, errA := time.Parse(companionDayLayout, a)
	tb, errB := time.Parse(companionDayLayout, b)
	if errA != nil || errB != nil {
		return 0
	}
	return int(tb.Sub(ta).Hours() / 24)
}

// dirCreationDay 返回目录的创建日期（本地时区 YYYY-MM-DD）；取不到或异常返回 ""。
// 老安装升级时用它回填真实的「第一次使用」日期，避免从升级当天重新计数。
func dirCreationDay(dir string) string {
	if dir == "" {
		return ""
	}
	info, err := os.Stat(dir)
	if err != nil {
		return ""
	}
	if data, ok := info.Sys().(*syscall.Win32FileAttributeData); ok {
		ct := time.Unix(0, data.CreationTime.Nanoseconds()).In(time.Local)
		if ct.Year() >= 2000 && !ct.After(time.Now()) {
			return ct.Format(companionDayLayout)
		}
	}
	return ""
}

// resolveFirstMet 决定有效的相遇日：空则用目录创建日回填；已存值与目录创建日取更早的一个，
// 以便旧版本已经误写成「升级当天」时也能自愈为真实的首次使用日期。
func resolveFirstMet(storedFirst, dirBirth, today string) string {
	cand := storedFirst
	if dirBirth != "" && daysBetween(dirBirth, today) >= 0 && (cand == "" || dirBirth < cand) {
		cand = dirBirth
	}
	return cand
}

// computeCompanion 依据 today 推进陪伴统计，全部为纯计算便于单元测试。
// firstMet/lastVisit 为 YYYY-MM-DD，streak 为当前连续天数。
// 返回：更新后的 firstMet、lastVisit、streak、在一起的天数、今天是否首次来访、是否初次相遇。
func computeCompanion(firstMet, lastVisit string, streak int, today string) (newFirst, newLast string, newStreak, daysTogether int, newDay, firstEver bool) {
	if firstMet == "" {
		return today, today, 1, 1, true, true
	}
	daysTogether = daysBetween(firstMet, today) + 1
	if daysTogether < 1 {
		daysTogether = 1
	}
	if lastVisit == today {
		if streak < 1 {
			streak = 1
		}
		return firstMet, lastVisit, streak, daysTogether, false, false
	}
	if lastVisit != "" && daysBetween(lastVisit, today) == 1 {
		newStreak = streak + 1
	} else {
		newStreak = 1
	}
	if newStreak < 1 {
		newStreak = 1
	}
	return firstMet, today, newStreak, daysTogether, true, false
}

func companionFieldValues(st map[string]interface{}) (firstMet, lastVisit string, streak int, lastGreet string) {
	firstMet = str(st["firstMetDay"], "")
	lastVisit = str(st["lastVisitDay"], "")
	streak = int(numOr(st["streakDays"], 0))
	lastGreet = str(st["lastGreetDay"], "")
	return
}

// advanceCompanion 以原始存值为基线推进一次陪伴统计，返回新值与"是否变化/是否新的一天"。
// 关键：变化比较必须对照原始存值（orig），不能用回填后的相遇日，否则
// 「已存相遇日更晚、应自愈为更早的目录创建日」这种情况会被误判为没有变化。
func advanceCompanion(origFirst, origLast string, origStreak int, dirBirth, today string) (newFirst, newLast string, newStreak int, newDay, changed bool) {
	firstMet := resolveFirstMet(origFirst, dirBirth, today)
	newFirst, newLast, newStreak, _, newDay, _ = computeCompanion(firstMet, origLast, origStreak, today)
	changed = newFirst != origFirst || newLast != origLast || newStreak != origStreak
	return
}

// touchCompanion 在启动时推进陪伴统计并落盘，同一自然日内重复调用不会重复累加。
func (a *App) touchCompanion() {
	today := localDay(time.Now())
	a.mu.Lock()
	if a.state == nil {
		a.mu.Unlock()
		return
	}
	origFirst, origLast, origStreak, _ := companionFieldValues(a.state)
	newFirst, newLast, newStreak, newDay, changed := advanceCompanion(origFirst, origLast, origStreak, dirCreationDay(a.userConfigDir()), today)
	if changed {
		a.state["firstMetDay"] = newFirst
		a.state["lastVisitDay"] = newLast
		a.state["streakDays"] = newStreak
	}
	a.mu.Unlock()
	if changed || newDay {
		a.saveState()
	}
}

// companionSnapshot 返回给前端的陪伴信息，不修改状态。
func (a *App) companionSnapshot() map[string]interface{} {
	today := localDay(time.Now())
	a.mu.Lock()
	var firstMet, lastGreet string
	var streak int
	if a.state != nil {
		firstMet, _, streak, lastGreet = companionFieldValues(a.state)
	}
	a.mu.Unlock()
	daysTogether := 1
	if firstMet != "" {
		daysTogether = daysBetween(firstMet, today) + 1
		if daysTogether < 1 {
			daysTogether = 1
		}
	}
	if streak < 1 {
		streak = 1
	}
	return map[string]interface{}{
		"firstMet":     firstMet,
		"days":         daysTogether,
		"streak":       streak,
		"greetedToday": lastGreet != "" && lastGreet == today,
	}
}

// MarkGreeted 由前端在当天第一次互动问候后调用，记录今天已问候。
func (a *App) MarkGreeted() map[string]interface{} {
	today := localDay(time.Now())
	a.mu.Lock()
	if a.state != nil && str(a.state["lastGreetDay"], "") != today {
		a.state["lastGreetDay"] = today
		a.mu.Unlock()
		a.saveState()
		return a.companionSnapshot()
	}
	a.mu.Unlock()
	return a.companionSnapshot()
}
