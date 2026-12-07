package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCollectWebviewTreeIncludesSelfChildren(t *testing.T) {
	// 当前进程至少没有 dafeiyu 的 WebView2 子进程（测试环境），
	// 只验证不会 panic 且返回切片。
	tree := collectWebviewTree(int32(os.Getpid()))
	if tree == nil {
		tree = []int32{}
	}
	for _, pid := range tree {
		if pid <= 0 {
			t.Fatalf("unexpected pid %d", pid)
		}
	}
}

func TestMaybeTrimSkipsWhenBusy(t *testing.T) {
	a := &App{state: map[string]interface{}{}}
	a.dragging = true
	// 忙时直接返回，不 panic、不动 wsTrimAt
	before := a.wsTrimAt
	a.maybeTrimWebviewMemory()
	if !a.wsTrimAt.Equal(before) {
		t.Fatal("busy state should not update wsTrimAt")
	}
}

func TestMaybeTrimSkipsPanel(t *testing.T) {
	a := &App{state: map[string]interface{}{}}
	a.panelOpen = true
	before := a.wsTrimAt
	a.maybeTrimWebviewMemory()
	if !a.wsTrimAt.Equal(before) {
		t.Fatal("open panel should not update wsTrimAt")
	}
}

func TestWebviewUserDataPathUnderConfigRoot(t *testing.T) {
	prevIso := isolatedMode
	isolatedMode = true
	t.Cleanup(func() { isolatedMode = prevIso })
	t.Setenv("APPDATA", t.TempDir())

	p := webviewUserDataPath()
	if p == "" {
		t.Fatal("empty path")
	}
	root := configRootDir()
	if !hasPathPrefix(p, root) {
		t.Fatalf("webview data path %q not under config root %q", p, root)
	}
	got := ensureWebviewDataDir()
	if got != p {
		t.Fatalf("ensure returned %q, want %q", got, p)
	}
	if st, err := os.Stat(p); err != nil || !st.IsDir() {
		t.Fatalf("ensure did not create dir: %v", err)
	}
}

func hasPathPrefix(p, prefix string) bool {
	p = filepath.Clean(p)
	prefix = filepath.Clean(prefix)
	return p == prefix || len(p) > len(prefix)+1 && p[:len(prefix)+1] == prefix+string(filepath.Separator)
}
