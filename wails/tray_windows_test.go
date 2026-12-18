package main

import (
	"testing"
	"time"
)

func TestNextTrayRetryDelay(t *testing.T) {
	cases := []struct {
		prev time.Duration
		want time.Duration
	}{
		{0, trayRetryMin},
		{trayRetryMin, trayRetryMin * 2},
		{time.Second, 2 * time.Second},
		{3 * time.Second, trayRetryMax},
		{trayRetryMax, trayRetryMax},
	}
	for _, c := range cases {
		if got := nextTrayRetryDelay(c.prev); got != c.want {
			t.Fatalf("nextTrayRetryDelay(%v) = %v, want %v", c.prev, got, c.want)
		}
	}
}
