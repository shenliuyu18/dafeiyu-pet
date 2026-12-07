package main

import (
	"os"
	"path/filepath"
)

// WebView2 用户数据目录。
//
// 默认情况下 WebView2 以可执行文件名在 %APPDATA%\<exe名>\EBWebView 建档，
// 每换一个 exe 名（开发、测试、隔离副本）就新建一份 ~72 MB 的缓存，长期累积
// 可达数 GB，且卸载难以清理干净。这里统一放到应用数据目录下，随完整版/Lite/
// 隔离版各自独立（命名带变体后缀），卸载时能连根删除。
func webviewUserDataPath() string {
	return filepath.Join(configRootDir(), "webview2")
}

// ensureWebviewDataDir 在启动前建好目录，避免 WebView2 因目录不存在回退到默认位置。
func ensureWebviewDataDir() string {
	p := webviewUserDataPath()
	_ = os.MkdirAll(p, 0o755)
	return p
}
