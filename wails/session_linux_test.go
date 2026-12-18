//go:build linux && !windows

package main

import "testing"

func TestIsWaylandSession(t *testing.T) {
	if !isWaylandSession("wayland", "", "x11") {
		t.Fatal("XDG_SESSION_TYPE=wayland should count as wayland")
	}
	if !isWaylandSession("", "wayland-0", "") {
		t.Fatal("WAYLAND_DISPLAY without DISPLAY should count as wayland")
	}
	if isWaylandSession("x11", "", ":0") {
		t.Fatal("x11 session must not count as wayland")
	}
	if !isWaylandSession("wayland", "wayland-0", ":0") {
		t.Fatal("XDG_SESSION_TYPE=wayland is a Wayland session even with XWayland DISPLAY")
	}
}
