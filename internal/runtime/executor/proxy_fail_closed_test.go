package executor

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/router-for-me/CLIProxyAPI/v8/internal/config"
	cliproxyauth "github.com/router-for-me/CLIProxyAPI/v8/sdk/cliproxy/auth"
)

func TestExecutorMalformedProxyNeverReachesUpstream(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("request reached the upstream directly")
	}))
	defer server.Close()
	auth := &cliproxyauth.Auth{ID: "blocked", ProxyURL: "127.0.0.1:7897"}

	dialer := newProxyAwareWebsocketDialer(context.Background(), &config.Config{}, auth)
	if conn, _, errDial := dialer.Dial("ws"+strings.TrimPrefix(server.URL, "http"), nil); errDial == nil {
		_ = conn.Close()
		t.Error("websocket dial succeeded, want blocked")
	}

	refreshClient, cleanup := newAntigravityOAuthHTTPClient(context.Background(), &config.Config{}, auth, 0)
	defer cleanup()
	for name, client := range map[string]*http.Client{
		"inference": newAntigravityHTTPClient(context.Background(), &config.Config{}, auth, 0),
		"refresh":   refreshClient,
	} {
		if resp, errGet := client.Get(server.URL); errGet == nil {
			_ = resp.Body.Close()
			t.Errorf("antigravity %s request succeeded, want blocked", name)
		}
	}
}
