//go:build !windows

package main

import (
	"bytes"
	"os"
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
