package main

import "testing"

// allowLoopbackDownloadsForTest 让更新/商店下载白名单在单测中接受 httptest 的 127.0.0.1。
// 生产构建不会打开这个开关。
func allowLoopbackDownloadsForTest(t *testing.T) {
	t.Helper()
	old := allowLoopbackDownloads
	allowLoopbackDownloads = true
	t.Cleanup(func() { allowLoopbackDownloads = old })
}
