package claude

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/router-for-me/CLIProxyAPI/v8/internal/config"
)

func TestOAuthMalformedProxyDoesNotConnect(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()

	roundTripper := newUtlsRoundTripper(&config.SDKConfig{ProxyURL: "127.0.0.1:7897"})
	if conn, errDial := roundTripper.dialer.Dial("tcp", server.Listener.Addr().String()); errDial == nil {
		_ = conn.Close()
		t.Fatal("dial succeeded, want blocked")
	}
}
