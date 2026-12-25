package live

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSidebandMalformedProxyDoesNotConnect(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("request reached the upstream directly")
	}))
	defer server.Close()

	if conn, _, errDial := newSidebandDialer("127.0.0.1:7897").Dial("ws"+strings.TrimPrefix(server.URL, "http"), nil); errDial == nil {
		_ = conn.Close()
		t.Fatal("dial succeeded, want blocked")
	}
}
