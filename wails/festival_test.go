package main

import (
	"testing"
	"time"
)

func TestFestivalKeyFor(t *testing.T) {
	cases := []struct {
		y, m, d int
		want    string
	}{
		{2026, 1, 1, "newyear"},
		{2026, 10, 1, "national"},
		{2026, 12, 25, "christmas"},
		{2026, 12, 31, "newyeareve"},
		{2026, 2, 17, "springfestival"}, // 春节
		{2026, 9, 25, "midautumn"},      // 中秋
		{2025, 1, 29, "springfestival"},
		{2025, 10, 6, "midautumn"},
		{2026, 3, 15, ""}, // 普通日子
		{2027, 12, 25, "christmas"},
	}
	for _, c := range cases {
		got := festivalKeyFor(time.Date(c.y, time.Month(c.m), c.d, 12, 0, 0, 0, time.Local))
		if got != c.want {
			t.Errorf("festivalKeyFor(%d-%02d-%02d)=%q want %q", c.y, c.m, c.d, got, c.want)
		}
	}
}

func TestFestivalCelebrated(t *testing.T) {
	cases := []struct {
		key, last, today string
		want             bool
	}{
		{"christmas", "2026-12-25", "2026-12-25", true},
		{"christmas", "2026-12-24", "2026-12-25", false},
		{"", "2026-12-25", "2026-12-25", false},
		{"", "", "2026-12-25", false},
	}
	for _, c := range cases {
		if got := festivalCelebrated(c.key, c.last, c.today); got != c.want {
			t.Errorf("festivalCelebrated(%q,%q,%q)=%v want %v", c.key, c.last, c.today, got, c.want)
		}
	}
}

func TestMarkFestivalPersists(t *testing.T) {
	today := localDay(time.Now())
	a := &App{state: map[string]interface{}{"lastFestivalDay": ""}}
	a.MarkFestival()
	if str(a.state["lastFestivalDay"], "") != today {
		t.Fatalf("lastFestivalDay=%q want %q", a.state["lastFestivalDay"], today)
	}
}
