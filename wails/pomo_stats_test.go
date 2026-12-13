package main

import "testing"

func TestPomoStats(t *testing.T) {
	a := &App{state: defaultState()}
	a.recordPomodoro(25)
	a.recordPomodoro(15)
	s := a.PomoStats()
	if s["today"] != 40.0 || s["week"] != 40.0 || s["total"] != 40.0 {
		t.Fatalf("stats mismatch: %#v", s)
	}
	days, _ := s["days"].([]interface{})
	if len(days) != 7 {
		t.Fatalf("days = %d", len(days))
	}
	last, _ := days[6].(map[string]interface{})
	if last["today"] != true || last["minutes"] != 40.0 {
		t.Fatalf("today bucket: %#v", last)
	}
}

func TestPomoStatsEmpty(t *testing.T) {
	a := &App{state: defaultState()}
	s := a.PomoStats()
	if s["today"] != 0.0 || s["total"] != 0.0 {
		t.Fatalf("empty stats should be zero: %#v", s)
	}
	if days, _ := s["days"].([]interface{}); len(days) != 7 {
		t.Fatalf("days = %d", len(days))
	}
}

func TestRecordPomodoroIgnoresNonPositive(t *testing.T) {
	a := &App{state: defaultState()}
	a.recordPomodoro(0)
	a.recordPomodoro(-5)
	s := a.PomoStats()
	if s["total"] != 0.0 {
		t.Fatalf("non-positive minutes recorded: %#v", s)
	}
}

func TestPomoStatsWeekdayFollowsLanguage(t *testing.T) {
	sets := map[string]map[string]bool{
		"en": {"Sun": true, "Mon": true, "Tue": true, "Wed": true, "Thu": true, "Fri": true, "Sat": true},
		"ja": {"日": true, "月": true, "火": true, "水": true, "木": true, "金": true, "土": true},
		"zh": {"周日": true, "周一": true, "周二": true, "周三": true, "周四": true, "周五": true, "周六": true},
	}
	a := &App{state: defaultState()}
	defer a.setUILang("zh")
	for lang, want := range sets {
		a.setUILang(lang)
		s := a.PomoStats()
		days, _ := s["days"].([]interface{})
		if len(days) != 7 {
			t.Fatalf("%s: days = %d", lang, len(days))
		}
		for _, raw := range days {
			d, _ := raw.(map[string]interface{})
			w, _ := d["weekday"].(string)
			if !want[w] {
				t.Fatalf("%s: weekday %q 不属于该语言标签集", lang, w)
			}
		}
	}
}
