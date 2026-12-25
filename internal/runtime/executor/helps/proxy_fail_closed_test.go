package helps

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/router-for-me/CLIProxyAPI/v8/internal/config"
	cliproxyauth "github.com/router-for-me/CLIProxyAPI/v8/sdk/cliproxy/auth"
	"github.com/router-for-me/CLIProxyAPI/v8/sdk/proxyutil"
	"golang.org/x/net/proxy"
)

var malformedProxyURLs = []string{"bad-value", "127.0.0.1:7897", "ftp://127.0.0.1:7897", "http://"}

// A malformed proxy-url must fail the request. It must never reach the upstream
// directly or through a lower-priority transport.
func TestMalformedProxyNeverReachesUpstream(t *testing.T) {
	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	builders := map[string]func(context.Context, *config.Config, *cliproxyauth.Auth) *http.Client{
		"standard": func(ctx context.Context, cfg *config.Config, auth *cliproxyauth.Auth) *http.Client {
			return NewProxyAwareHTTPClient(ctx, cfg, auth, 0)
		},
		"utls": func(ctx context.Context, cfg *config.Config, auth *cliproxyauth.Auth) *http.Client {
			return NewUtlsHTTPClient(ctx, cfg, auth, 0)
		},
		"meta": func(ctx context.Context, cfg *config.Config, auth *cliproxyauth.Auth) *http.Client {
			return NewMetaHTTPClient(ctx, cfg, auth, "secret", MetaTransportLane("test"), 0)
		},
		"devin": func(ctx context.Context, cfg *config.Config, auth *cliproxyauth.Auth) *http.Client {
			return NewDevinHTTPClient(ctx, cfg, auth, 0)
		},
	}
	pool := &cliproxyauth.ProxyConnectionPoolOverride{}
	for name, build := range builders {
		for _, proxyURL := range malformedProxyURLs {
			globalCfg := &config.Config{}
			globalCfg.ProxyURL = proxyURL
			cases := map[string]*http.Client{
				"global": build(context.Background(), globalCfg, nil),
				"auth":   build(context.Background(), &config.Config{}, &cliproxyauth.Auth{ID: "a", ProxyURL: proxyURL}),
				"pooled": build(context.Background(), &config.Config{}, &cliproxyauth.Auth{ID: "p", ProxyURL: proxyURL, ProxyConnectionPool: pool}),
			}
			if name != "devin" { // Devin intentionally prefers an injected round tripper.
				ctx := context.WithValue(context.Background(), "cliproxy.roundtripper", http.DefaultTransport)
				cases["context"] = build(ctx, globalCfg, nil)
			}
			for source, client := range cases {
				resp, errGet := client.Get(server.URL)
				if errGet == nil {
					_ = resp.Body.Close()
					t.Errorf("%s/%s proxy %q: request succeeded, want blocked", name, source, proxyURL)
				} else if !strings.Contains(errGet.Error(), "blocked") {
					t.Errorf("%s/%s proxy %q: error = %v, want a blocked error", name, source, proxyURL, errGet)
				}
			}
		}
	}
	if got := hits.Load(); got != 0 {
		t.Fatalf("upstream received %d direct requests, want 0", got)
	}
}

func TestRequireProxyFingerprintDialersDoNotConnect(t *testing.T) {
	proxyutil.SetRequireProxy(true)
	t.Cleanup(func() { proxyutil.SetRequireProxy(false) })
	for _, proxyURL := range []string{"", "direct"} {
		for name, dialer := range map[string]proxy.Dialer{
			"claude": claudeCodeDialer(proxyURL),
			"chrome": newUtlsRoundTripper(proxyURL).dialer,
		} {
			if _, blocked := dialer.(proxyutil.Blocked); !blocked {
				t.Errorf("%s proxy %q: dialer = %T, want blocked", name, proxyURL, dialer)
			}
		}
	}
}

func TestMalformedProxyFingerprintDialersDoNotConnect(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()
	addr := server.Listener.Addr().String()

	for _, proxyURL := range malformedProxyURLs {
		for name, dialer := range map[string]proxy.Dialer{
			"claude": claudeCodeDialer(proxyURL),
			"chrome": newUtlsRoundTripper(proxyURL).dialer,
		} {
			if conn, errDial := dialer.Dial("tcp", addr); errDial == nil {
				_ = conn.Close()
				t.Errorf("%s proxy %q: dial succeeded, want blocked", name, proxyURL)
			}
			contextDialer, ok := dialer.(proxy.ContextDialer)
			if !ok {
				t.Fatalf("%s dialer %T does not support cancellation", name, dialer)
			}
			if conn, errDial := contextDialer.DialContext(context.Background(), "tcp", addr); errDial == nil {
				_ = conn.Close()
				t.Errorf("%s proxy %q: context dial succeeded, want blocked", name, proxyURL)
			}
		}
	}
}
