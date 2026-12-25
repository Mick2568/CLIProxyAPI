package cliproxy

import (
	"net/http"
	"strings"
	"testing"

	coreauth "github.com/router-for-me/CLIProxyAPI/v8/sdk/cliproxy/auth"
)

func TestRoundTripperForDirectBypassesProxy(t *testing.T) {
	t.Parallel()

	provider := newDefaultRoundTripperProvider()
	rt := provider.RoundTripperFor(&coreauth.Auth{ProxyURL: "direct"})
	transport, ok := rt.(*http.Transport)
	if !ok {
		t.Fatalf("transport type = %T, want *http.Transport", rt)
	}
	if transport.Proxy != nil {
		t.Fatal("expected direct transport to disable proxy function")
	}
}

func TestRoundTripperForMalformedProxyBlocksRequests(t *testing.T) {
	t.Parallel()

	rt := newDefaultRoundTripperProvider().RoundTripperFor(&coreauth.Auth{ProxyURL: "127.0.0.1:7897"})
	if rt == nil {
		t.Fatal("round tripper = nil, want a blocking round tripper")
	}
	req, errRequest := http.NewRequest(http.MethodGet, "http://127.0.0.1:1", nil)
	if errRequest != nil {
		t.Fatal(errRequest)
	}
	if _, errRoundTrip := rt.RoundTrip(req); errRoundTrip == nil || !strings.Contains(errRoundTrip.Error(), "blocked") {
		t.Fatalf("error = %v, want a blocked error", errRoundTrip)
	}
}
