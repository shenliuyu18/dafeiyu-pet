//go:build !windows

package main

// 非 Windows 的密钥加密实现：用操作系统钥匙串保存一把主密钥，
// 再用 AES-256-GCM 加密业务密钥（API Key）。
//   - Linux：Secret Service（libsecret 的 secret-tool / gnome-keyring）
//   - macOS：登录钥匙串（security 命令行）
// 这样 state.json 里只落 "enc:<密文>"，与 Windows DPAPI 的语义一致。

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"sync"

	goruntime "runtime"
)

const (
	masterService = "dafeiyu-master"
	masterAccount = "default"
)

var (
	masterOnce sync.Once
	masterKey  []byte
	masterErr  error
)

// dpapiProtect 保留与 Windows 相同的函数名，内部改为平台钥匙串 + AES-GCM。
func dpapiProtect(data []byte) ([]byte, error) {
	key, err := getMasterKey()
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return gcm.Seal(nonce, nonce, data, nil), nil
}

func dpapiUnprotect(data []byte) ([]byte, error) {
	key, err := getMasterKey()
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	ns := gcm.NonceSize()
	if len(data) < ns {
		return nil, errors.New("密文长度不合法")
	}
	nonce, ct := data[:ns], data[ns:]
	return gcm.Open(nil, nonce, ct, nil)
}

// getMasterKey 从钥匙串取主密钥；首次使用时随机生成并写回钥匙串。
func getMasterKey() ([]byte, error) {
	masterOnce.Do(func() {
		b64, err := keyringGet()
		if err == nil && strings.TrimSpace(b64) != "" {
			if raw, derr := base64.StdEncoding.DecodeString(strings.TrimSpace(b64)); derr == nil && len(raw) == 32 {
				masterKey = raw
				return
			}
		}
		// 没有现成主密钥：生成 32 字节并保存
		raw := make([]byte, 32)
		if _, rerr := rand.Read(raw); rerr != nil {
			masterErr = rerr
			return
		}
		if serr := keyringSet(base64.StdEncoding.EncodeToString(raw)); serr != nil {
			masterErr = fmt.Errorf("写入系统钥匙串失败: %w", serr)
			return
		}
		masterKey = raw
	})
	if masterErr != nil {
		return nil, masterErr
	}
	return masterKey, nil
}

func keyringGet() (string, error) {
	if goruntime.GOOS == "darwin" {
		out, err := exec.Command("security", "find-generic-password", "-a", masterAccount, "-s", masterService, "-w").Output()
		if err != nil {
			return "", err
		}
		return strings.TrimSpace(string(out)), nil
	}
	out, err := exec.Command("secret-tool", "lookup", "service", masterService, "account", masterAccount).Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func keyringSet(value string) error {
	if goruntime.GOOS == "darwin" {
		// -U 表示已存在则更新
		return exec.Command("security", "add-generic-password", "-U",
			"-a", masterAccount, "-s", masterService, "-w", value).Run()
	}
	cmd := exec.Command("secret-tool", "store", "--label", "大肥鱼主密钥",
		"service", masterService, "account", masterAccount)
	cmd.Stdin = strings.NewReader(value)
	return cmd.Run()
}
