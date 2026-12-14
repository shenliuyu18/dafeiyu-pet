//go:build !windows

package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSwapAppImageAtomically(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "dafeiyu.AppImage")
	if err := os.WriteFile(target, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}
	newFile := filepath.Join(dir, "download.AppImage")
	if err := os.WriteFile(newFile, []byte("new-binary"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := swapAppImage(newFile, target); err != nil {
		t.Fatalf("swap failed: %v", err)
	}
	b, err := os.ReadFile(target)
	if err != nil || string(b) != "new-binary" {
		t.Fatalf("target not replaced: %q err=%v", b, err)
	}
	st, err := os.Stat(target)
	if err != nil || st.Mode().Perm()&0o111 == 0 {
		t.Fatalf("target not executable: %v %v", st.Mode(), err)
	}
	if _, err := os.Stat(target + ".new"); err == nil {
		t.Fatal("temporary .new file left behind")
	}
	if err := os.WriteFile(newFile, []byte("new2"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := swapAppImage(newFile, target); err != nil {
		t.Fatalf("second swap failed: %v", err)
	}
	if b, _ := os.ReadFile(target); string(b) != "new2" {
		t.Fatalf("second swap wrong content: %q", b)
	}
}
