package codex

import (
	"context"
	"testing"

	"github.com/router-for-me/CLIProxyAPI/v8/internal/config"
)

// A malformed proxy never sends the grant, so it must not leave a durable receipt
// that keeps rejecting the refresh token after the proxy setting is corrected.
func TestRefreshBlockedByMalformedProxyStaysRetryable(t *testing.T) {
	cfg := &config.Config{AuthDir: t.TempDir()}
	for _, proxyURL := range []string{"bogus", "http://127.0.0.1:1"} {
		cfg.ProxyURL = proxyURL
		_, errRefresh := NewCodexAuth(cfg).RefreshTokens(context.Background(), "blocked-proxy-refresh-token")
		if !IsRefreshPreSendError(errRefresh) || IsRefreshOutcomeUnknown(errRefresh) {
			t.Fatalf("proxy %q: error = %v, want a retryable pre-send error", proxyURL, errRefresh)
		}
	}
}
