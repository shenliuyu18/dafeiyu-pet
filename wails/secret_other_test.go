//go:build !windows

package main

import (
	"bytes"
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestSecretRoundTrip 验证非 Windows 的钥匙串 + AES-GCM 密钥加解密往返。
// 需要真实的 Secret Service / Keychain，默认跳过，由 DAFEIYU_SECRET_TEST=1 触发。
func TestSecretRoundTrip(t *testing.T) {
	if os.Getenv("DAFEIYU_SECRET_TEST") == "" {
		t.Skip("需要系统钥匙串，设置 DAFEIYU_SECRET_TEST=1 后再跑")
	}
	plain := []byte("sk-test-1234567890")
	enc, err := dpapiProtect(plain)
	if err != nil {
		t.Fatalf("加密失败: %v", err)
	}
	if bytes.Equal(enc, plain) {
		t.Fatalf("密文与明文相同，说明根本没有加密")
	}
	dec, err := dpapiUnprotect(enc)
	if err != nil {
		t.Fatalf("解密失败: %v", err)
	}
	if string(dec) != string(plain) {
		t.Fatalf("往返不一致: got %q want %q", dec, plain)
	}
	// 第二次加密必须产生不同密文（随机 nonce）
	enc2, _ := dpapiProtect(plain)
	if bytes.Equal(enc, enc2) {
		t.Fatalf("两次加密结果相同，nonce 未随机化")
	}
}

// TestFallbackMasterKeyFile 验证钥匙串不可用时的 0600 本地密钥文件降级可往返读写。
func TestFallbackMasterKeyFile(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("HOME", dir)
	raw := bytes.Repeat([]byte{7}, 32)
	b64 := base64.StdEncoding.EncodeToString(raw)
	if err := writeFallbackMasterKey(b64); err != nil {
		t.Fatalf("writeFallbackMasterKey: %v", err)
	}
	p := secretFallbackPath()
	if !strings.HasPrefix(filepath.Clean(p), filepath.Clean(dir)+string(filepath.Separator)) {
		t.Fatalf("fallback path should live inside config dir: %q", p)
	}
	if info, err := os.Stat(p); err != nil {
		t.Fatalf("stat fallback key: %v", err)
	} else if info.Mode().Perm()&0o077 != 0 {
		t.Fatalf("fallback key permissions too open: %v", info.Mode().Perm())
	}
	got, ok := readFallbackMasterKey()
	if !ok || !bytes.Equal(got, raw) {
		t.Fatalf("readFallbackMasterKey = %v, %v; want original key", got, ok)
	}
}
