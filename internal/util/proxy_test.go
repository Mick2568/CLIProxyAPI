package util

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/router-for-me/CLIProxyAPI/v8/sdk/config"
)

func TestSetProxyMalformedURLBlocksRequests(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("request reached the upstream directly")
	}))
	defer server.Close()

	client := SetProxy(&config.SDKConfig{ProxyURL: "127.0.0.1:7897"}, &http.Client{})
	if resp, errGet := client.Get(server.URL); errGet == nil {
		_ = resp.Body.Close()
		t.Fatal("request succeeded, want blocked")
	}
}

func TestSetProxyEmptyURLKeepsClientTransport(t *testing.T) {
	if client := SetProxy(&config.SDKConfig{}, &http.Client{}); client.Transport != nil {
		t.Fatalf("transport = %T, want nil", client.Transport)
	}
}
