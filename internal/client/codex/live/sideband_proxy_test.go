package live

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/router-for-me/CLIProxyAPI/v8/internal/config"
	"github.com/router-for-me/CLIProxyAPI/v8/sdk/proxyutil"
)

func TestRequireProxyDropsMediaICEServers(t *testing.T) {
	relayConfig := config.CodexLiveMediaRelayConfig{
		Enabled:    true,
		ICEServers: []config.CodexLiveICEServer{{URLs: []string{"stun:192.0.2.1:3478"}}},
	}
	for required, want := range map[bool]int{false: 1, true: 0} {
		proxyutil.SetRequireProxy(required)
		relay, errRelay := newMediaRelay(relayConfig, nil)
		proxyutil.SetRequireProxy(false)
		if errRelay != nil {
			t.Fatal(errRelay)
		}
		if got := len(relay.(*pionMediaRelay).configuration.ICEServers); got != want {
			t.Errorf("require-proxy %t: ICE servers = %d, want %d", required, got, want)
		}
	}
}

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
