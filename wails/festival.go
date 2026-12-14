package main

import "time"

// 节日自动祝福：判断"今天"是不是节日，供前端在当天首次启动时播放主题动作 + 祝福。
// 农历节日（春节/中秋）不做天文换算，而是按公历日期表覆盖近年，简单可靠。

type festivalDef struct {
	key   string
	month time.Month
	day   int
}

// solarFestivals 固定公历节日。
var solarFestivals = []festivalDef{
	{"newyear", time.January, 1},
	{"national", time.October, 1},
	{"christmas", time.December, 25},
	{"newyeareve", time.December, 31},
}

// lunarFestival 按年给出公历日期（"MM-DD"）的农历节日。
type lunarFestival struct {
	key   string
	dates map[int]string
}

var lunarFestivals = []lunarFestival{
	{"springfestival", map[int]string{
		2024: "02-10", 2025: "01-29", 2026: "02-17", 2027: "02-06",
		2028: "01-26", 2029: "02-13", 2030: "02-03",
	}},
	{"midautumn", map[int]string{
		2024: "09-17", 2025: "10-06", 2026: "09-25", 2027: "09-15",
		2028: "10-03", 2029: "09-22", 2030: "09-12",
	}},
}

// festivalKeyFor 返回某天的节日 key（非节日返回空串）。
func festivalKeyFor(t time.Time) string {
	lt := t.In(time.Local)
	for _, f := range solarFestivals {
		if lt.Month() == f.month && lt.Day() == f.day {
			return f.key
		}
	}
	md := lt.Format("01-02")
	year := lt.Year()
	for _, lf := range lunarFestivals {
		if lf.dates[year] == md {
			return lf.key
		}
	}
	return ""
}

// festivalCelebrated 判断今天是否已庆祝：必须有节日且记录日等于今天。
func festivalCelebrated(key, last, today string) bool {
	return key != "" && last == today
}

// FestivalStatus 返回今天的节日信息与是否已庆祝。
func (a *App) FestivalStatus() map[string]interface{} {
	now := time.Now()
	today := localDay(now)
	key := festivalKeyFor(now)
	a.mu.Lock()
	last := ""
	if a.state != nil {
		last = str(a.state["lastFestivalDay"], "")
	}
	a.mu.Unlock()
	return map[string]interface{}{
		"key":             key,
		"date":            today,
		"celebratedToday": festivalCelebrated(key, last, today),
	}
}

// MarkFestival 记录今天已庆祝，避免同一天重复。
func (a *App) MarkFestival() map[string]interface{} {
	today := localDay(time.Now())
	a.mu.Lock()
	if a.state != nil {
		a.state["lastFestivalDay"] = today
	}
	a.mu.Unlock()
	a.saveState()
	return a.FestivalStatus()
}
