//go:build !windows

package main

// 非 Windows 的密钥加密实现：用操作系统钥匙串保存一把主密钥，
// 再用 AES-256-GCM 加密业务密钥（API Key）。
//   - Linux：Secret Service（libsecret 的 secret-tool / gnome-keyring）
//   - macOS：登录钥匙串（security 命令行）
// 钥匙串不可用时（如精简 Linux 未装 secret-tool / 无 Secret Service），退回配置目录下
// 0600 权限的 master.key 文件并记日志，不再把 API Key 以 plain: 明文落盘。
// 这样 state.json 里只落 "enc:<密文>"，与 Windows DPAPI 的语义一致。

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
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

func decodeMasterKey(b64 string) ([]byte, bool) {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(b64))
	if err != nil || len(raw) != 32 {
		return nil, false
	}
	return raw, true
}

// secretFallbackPath 是钥匙串不可用时的本地主密钥文件（权限 0600，位于用户配置目录）。
func secretFallbackPath() string {
	return filepath.Join(configRootDir(), "master.key")
}

func readFallbackMasterKey() ([]byte, bool) {
	b, err := os.ReadFile(secretFallbackPath())
	if err != nil {
		return nil, false
	}
	return decodeMasterKey(string(b))
}

func writeFallbackMasterKey(b64 string) error {
	dir := configRootDir()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp := secretFallbackPath() + ".tmp"
	if err := os.WriteFile(tmp, []byte(b64+"\n"), 0o600); err != nil {
		return err
	}
	if err := os.Chmod(tmp, 0o600); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, secretFallbackPath()); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return os.Chmod(secretFallbackPath(), 0o600)
}

// getMasterKey 从钥匙串取主密钥；首次使用时随机生成并写回钥匙串。
// 钥匙串不可用时读写 0600 本地 master.key 文件（同一语义：只加密存盘）。
func getMasterKey() ([]byte, error) {
	masterOnce.Do(func() {
		if b64, err := keyringGet(); err == nil {
			if raw, ok := decodeMasterKey(b64); ok {
				masterKey = raw
				return
			}
		}
		if raw, ok := readFallbackMasterKey(); ok {
			masterKey = raw
			return
		}
		// 没有现成主密钥：生成 32 字节并保存
		raw := make([]byte, 32)
		if _, rerr := rand.Read(raw); rerr != nil {
			masterErr = rerr
			return
		}
		b64 := base64.StdEncoding.EncodeToString(raw)
		if serr := keyringSet(b64); serr != nil {
			if ferr := writeFallbackMasterKey(b64); ferr != nil {
				masterErr = fmt.Errorf("写入系统钥匙串失败（%v），写入本地密钥文件也失败: %w", serr, ferr)
				return
			}
			crashLog("secret", "系统钥匙串不可用，已改用本地 0600 密钥文件: "+serr.Error())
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
