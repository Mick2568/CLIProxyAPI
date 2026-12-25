package management

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/router-for-me/CLIProxyAPI/v8/internal/config"
	coreauth "github.com/router-for-me/CLIProxyAPI/v8/sdk/cliproxy/auth"
	"github.com/router-for-me/CLIProxyAPI/v8/sdk/proxyutil"
)

// Clearing the global proxy at runtime must not open a direct path.
func TestAPICallTransportRequireProxyBlocksMissingProxy(t *testing.T) {
	proxyutil.SetRequireProxy(true)
	t.Cleanup(func() { proxyutil.SetRequireProxy(false) })

	h := &Handler{cfg: &config.Config{}}
	for name, auth := range map[string]*coreauth.Auth{"no credential": nil, "credential": {ID: "a"}} {
		ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
		req, errRequest := http.NewRequestWithContext(ctx, http.MethodGet, "http://192.0.2.1/", nil)
		if errRequest != nil {
			t.Fatal(errRequest)
		}
		resp, errDo := (&http.Client{Transport: h.apiCallTransport(auth, "")}).Do(req)
		cancel()
		if errDo == nil {
			_ = resp.Body.Close()
		}
		if !errors.Is(errDo, proxyutil.ErrProxyRequired) {
			t.Errorf("%s: error = %v, want ErrProxyRequired", name, errDo)
		}
	}
}
