package main

import "testing"

func TestCursorOverHitBox(t *testing.T) {
	hit := RegionBox{X: 100, Y: 100, W: 50, H: 50, Hit: true}
	if !cursorOver(hit, nil, 0, 0, 1, true, 95, 100) {
		t.Fatal("edge with 6px tolerance should count as over")
	}
	if cursorOver(hit, nil, 0, 0, 1, true, 80, 80) {
		t.Fatal("far point should not be over")
	}
	if cursorOver(hit, nil, 0, 0, 1, false, 100, 100) {
		t.Fatal("before petInit should not be over")
	}
}

func TestCursorOverFallbackBoxUsesScale(t *testing.T) {
	if !cursorOver(RegionBox{}, nil, 10, 20, 2, true, 10+76*2, 20+144*2) {
		t.Fatal("fallback box should scale with petScale")
	}
	if cursorOver(RegionBox{}, nil, 10, 20, 2, true, 10+76*2-50, 20+144*2) {
		t.Fatal("outside fallback box should not be over")
	}
}

func TestCursorOverSoftBox(t *testing.T) {
	boxes := []RegionBox{
		{X: 300, Y: 50, W: 100, H: 40, Soft: true},
		{X: 500, Y: 50, W: 100, H: 40, Hit: true},
	}
	hit := RegionBox{X: 100, Y: 100, W: 50, H: 50, Hit: true}
	if !cursorOver(hit, boxes, 0, 0, 1, true, 302, 52) {
		t.Fatal("soft bubble box should count as over")
	}
	if cursorOver(hit, boxes, 0, 0, 1, true, 505, 55) {
		t.Fatal("non-soft box outside hit should not count")
	}
}
