package executor

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/router-for-me/CLIProxyAPI/v8/internal/config"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/runtime/executor/helps"
	cliproxyauth "github.com/router-for-me/CLIProxyAPI/v8/sdk/cliproxy/auth"
	"github.com/router-for-me/CLIProxyAPI/v8/sdk/proxyutil"
)

// With require-proxy on, a missing or "direct" proxy must block every upstream path.
func TestRequireProxyBlocksEveryUpstreamClient(t *testing.T) {
	proxyutil.SetRequireProxy(true)
	t.Cleanup(func() { proxyutil.SetRequireProxy(false) })
	cfg := &config.Config{}

	for _, proxyURL := range []string{"", "direct"} {
		auth := &cliproxyauth.Auth{ID: "require-proxy" + proxyURL, ProxyURL: proxyURL}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		refreshClient, cleanup := newAntigravityOAuthHTTPClient(ctx, cfg, auth, 0)
		for name, client := range map[string]*http.Client{
			"standard":              helps.NewProxyAwareHTTPClient(ctx, cfg, auth, 0),
			"utls":                  helps.NewUtlsHTTPClient(ctx, cfg, auth, 0),
			"meta":                  helps.NewMetaHTTPClient(ctx, cfg, auth, "secret", helps.MetaTransportLane("test"), 0),
			"devin":                 helps.NewDevinHTTPClient(ctx, cfg, auth, 0),
			"antigravity inference": newAntigravityHTTPClient(ctx, cfg, auth, 0),
			"antigravity refresh":   refreshClient,
		} {
			reqCtx, cancelRequest := context.WithTimeout(context.Background(), 300*time.Millisecond)
			req, errRequest := http.NewRequestWithContext(reqCtx, http.MethodGet, "https://192.0.2.1/", nil)
			if errRequest != nil {
				t.Fatal(errRequest)
			}
			resp, errDo := client.Do(req)
			cancelRequest()
			if errDo == nil {
				_ = resp.Body.Close()
			}
			if !errors.Is(errDo, proxyutil.ErrProxyRequired) {
				t.Errorf("%s proxy %q: error = %v, want ErrProxyRequired", name, proxyURL, errDo)
			}
		}
		if conn, _, errDial := newProxyAwareWebsocketDialer(ctx, cfg, auth).DialContext(ctx, "wss://192.0.2.1/", nil); !errors.Is(errDial, proxyutil.ErrProxyRequired) {
			if conn != nil {
				_ = conn.Close()
			}
			t.Errorf("websocket proxy %q: error = %v, want ErrProxyRequired", proxyURL, errDial)
		}
		cleanup()
		cancel()
	}
}
