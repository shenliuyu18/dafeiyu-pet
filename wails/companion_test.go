package main

import (
	"path/filepath"
	"testing"
	"time"
)

func TestDaysBetween(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"2026-12-01", "2026-12-14", 13},
		{"2026-12-14", "2026-12-14", 0},
		{"2026-12-14", "2026-12-13", -1},
		{"bad", "2026-12-14", 0},
	}
	for _, c := range cases {
		if got := daysBetween(c.a, c.b); got != c.want {
			t.Errorf("daysBetween(%q,%q)=%d want %d", c.a, c.b, got, c.want)
		}
	}
}

func TestComputeCompanion(t *testing.T) {
	type out struct {
		first, last       string
		streak, days      int
		newDay, firstEver bool
	}
	cases := []struct {
		name                string
		firstMet, lastVisit string
		streak              int
		today               string
		want                out
	}{
		{
			name:     "初次相遇",
			firstMet: "", lastVisit: "", streak: 0, today: "2026-12-14",
			want: out{"2026-12-14", "2026-12-14", 1, 1, true, true},
		},
		{
			name:     "同一天重复访问不累加",
			firstMet: "2026-12-10", lastVisit: "2026-12-14", streak: 3, today: "2026-12-14",
			want: out{"2026-12-10", "2026-12-14", 3, 5, false, false},
		},
		{
			name:     "连续第二天递增",
			firstMet: "2026-12-10", lastVisit: "2026-12-13", streak: 3, today: "2026-12-14",
			want: out{"2026-12-10", "2026-12-14", 4, 5, true, false},
		},
		{
			name:     "断档后重置为 1",
			firstMet: "2026-12-10", lastVisit: "2026-12-11", streak: 2, today: "2026-12-14",
			want: out{"2026-12-10", "2026-12-14", 1, 5, true, false},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f, l, s, d, nd, fe := computeCompanion(c.firstMet, c.lastVisit, c.streak, c.today)
			got := out{f, l, s, d, nd, fe}
			if got != c.want {
				t.Fatalf("computeCompanion()=%+v want %+v", got, c.want)
			}
		})
	}
}

func TestCompanionSnapshotAndGreet(t *testing.T) {
	today := localDay(time.Now())
	a := &App{state: map[string]interface{}{
		"firstMetDay":  today,
		"lastVisitDay": today,
		"streakDays":   3,
	}}
	snap := a.companionSnapshot()
	if snap["days"].(int) != 1 || snap["streak"].(int) != 3 {
		t.Fatalf("snapshot days/streak = %v/%v", snap["days"], snap["streak"])
	}
	if snap["greetedToday"].(bool) {
		t.Fatal("greetedToday should be false before greeting")
	}
	after := a.MarkGreeted()
	if !after["greetedToday"].(bool) {
		t.Fatal("greetedToday should be true after MarkGreeted")
	}
	if str(a.state["lastGreetDay"], "") != today {
		t.Fatalf("lastGreetDay=%q want %q", a.state["lastGreetDay"], today)
	}
	// 再调用仍为 true 且不报错
	if again := a.MarkGreeted(); !again["greetedToday"].(bool) {
		t.Fatal("greetedToday should stay true")
	}
}

func TestResolveFirstMet(t *testing.T) {
	cases := []struct {
		name, stored, birth, today, want string
	}{
		{"已存更早则保留", "2026-10-01", "2026-10-15", "2026-12-14", "2026-10-01"},
		{"空则回填目录创建日", "", "2026-10-15", "2026-12-14", "2026-10-15"},
		{"已存更晚（误写为升级当天）自愈为更早", "2026-12-14", "2026-10-15", "2026-12-14", "2026-10-15"},
		{"目录创建日在未来则忽略", "", "2027-01-01", "2026-12-14", ""},
		{"都没有则留空", "", "", "2026-12-14", ""},
	}
	for _, c := range cases {
		if got := resolveFirstMet(c.stored, c.birth, c.today); got != c.want {
			t.Errorf("%s: resolveFirstMet=%q want %q", c.name, got, c.want)
		}
	}
}

func TestDirCreationDay(t *testing.T) {
	dir := t.TempDir()
	got := dirCreationDay(dir)
	if got == "" {
		t.Fatal("dirCreationDay 对真实目录不应返回空")
	}
	if len(got) != 10 || got[4] != '-' || got[7] != '-' {
		t.Fatalf("dirCreationDay 返回的不是日期: %q", got)
	}
	if dirCreationDay(filepath.Join(dir, "does-not-exist")) != "" {
		t.Fatal("不存在的目录应返回空")
	}
}

func TestAdvanceCompanion(t *testing.T) {
	cases := []struct {
		name                    string
		origFirst, origLast     string
		origStreak              int
		dirBirth, today         string
		wantFirst, wantLast     string
		wantStreak              int
		wantNewDay, wantChanged bool
	}{
		{
			name: "已存相遇日更晚应自愈为更早的目录创建日", origFirst: "2026-12-14", origLast: "2026-12-14", origStreak: 1,
			dirBirth: "2026-10-15", today: "2026-12-14",
			wantFirst: "2026-10-15", wantLast: "2026-12-14", wantStreak: 1, wantNewDay: false, wantChanged: true,
		},
		{
			name: "全新安装首次相遇", origFirst: "", origLast: "", origStreak: 0,
			dirBirth: "", today: "2026-12-14",
			wantFirst: "2026-12-14", wantLast: "2026-12-14", wantStreak: 1, wantNewDay: true, wantChanged: true,
		},
		{
			name: "已经正确则不变", origFirst: "2026-10-15", origLast: "2026-12-14", origStreak: 1,
			dirBirth: "2026-10-15", today: "2026-12-14",
			wantFirst: "2026-10-15", wantLast: "2026-12-14", wantStreak: 1, wantNewDay: false, wantChanged: false,
		},
		{
			name: "连续第二天累计", origFirst: "2026-10-15", origLast: "2026-12-13", origStreak: 3,
			dirBirth: "2026-10-15", today: "2026-12-14",
			wantFirst: "2026-10-15", wantLast: "2026-12-14", wantStreak: 4, wantNewDay: true, wantChanged: true,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f, l, s, nd, ch := advanceCompanion(c.origFirst, c.origLast, c.origStreak, c.dirBirth, c.today)
			if f != c.wantFirst || l != c.wantLast || s != c.wantStreak || nd != c.wantNewDay || ch != c.wantChanged {
				t.Fatalf("advanceCompanion()=(%q,%q,%d,newDay=%v,changed=%v) want (%q,%q,%d,newDay=%v,changed=%v)",
					f, l, s, nd, ch, c.wantFirst, c.wantLast, c.wantStreak, c.wantNewDay, c.wantChanged)
			}
		})
	}
}
