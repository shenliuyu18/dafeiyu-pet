package main

import (
	"net/http/httptest"
	"testing"
)

func TestDebugRequestAllowed(t *testing.T) {
	oldPort, oldToken := debugPort, debugToken
	defer func() { debugPort, debugToken = oldPort, oldToken }()
	debugPort = 9336
	debugToken = "secret-token"

	good := httptest.NewRequest("POST", "http://127.0.0.1:9336/js", nil)
	good.Header.Set("X-Pet-Debug-Token", "secret-token")
	if !debugRequestAllowed(good) {
		t.Fatal("正确的 Host + token 应被放行")
	}

	badHost := httptest.NewRequest("POST", "http://127.0.0.1:9337/js", nil)
	badHost.Header.Set("X-Pet-Debug-Token", "secret-token")
	if debugRequestAllowed(badHost) {
		t.Fatal("Host 不匹配时应拒绝")
	}

	badToken := httptest.NewRequest("POST", "http://127.0.0.1:9336/js", nil)
	badToken.Header.Set("X-Pet-Debug-Token", "other-token")
	if debugRequestAllowed(badToken) {
		t.Fatal("token 不匹配时应拒绝")
	}

	missing := httptest.NewRequest("GET", "http://127.0.0.1:9336/state", nil)
	if debugRequestAllowed(missing) {
		t.Fatal("缺少 token 时应拒绝")
	}
}

func TestDebugRequestRejectsWhenTokenUnset(t *testing.T) {
	oldPort, oldToken := debugPort, debugToken
	defer func() { debugPort, debugToken = oldPort, oldToken }()
	debugPort = 9336
	debugToken = ""

	r := httptest.NewRequest("GET", "http://127.0.0.1:9336/state", nil)
	if debugRequestAllowed(r) {
		t.Fatal("未生成 token 时不能放行空 token 请求")
	}
}
