package proxyutil

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// publicURL is a documentation address: a direct attempt times out instead of
// reaching anyone.
const publicURL = "http://192.0.2.1/"

func getWithTimeout(client *http.Client, url string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	req, errRequest := http.NewRequestWithContext(ctx, http.MethodPost, url, strings.NewReader("body"))
	if errRequest != nil {
		return errRequest
	}
	resp, errDo := client.Do(req)
	if errDo != nil {
		return errDo
	}
	return resp.Body.Close()
}

func TestRequireProxyBlocksDirectConnections(t *testing.T) {
	earlyClone := http.DefaultTransport.(*http.Transport).Clone()
	SetRequireProxy(true)
	t.Cleanup(func() { SetRequireProxy(false) })

	for _, raw := range []string{"", " ", "direct", "NONE"} {
		if transport, _, errBuild := BuildHTTPTransport(raw); !errors.Is(errBuild, ErrProxyRequired) || transport != nil {
			t.Errorf("BuildHTTPTransport(%q) = %v, %v; want ErrProxyRequired", raw, transport, errBuild)
		}
		if dialer, _, errBuild := BuildDialer(raw); !errors.Is(errBuild, ErrProxyRequired) || dialer != nil {
			t.Errorf("BuildDialer(%q) = %v, %v; want ErrProxyRequired", raw, dialer, errBuild)
		}
	}

	// Clients without their own transport, and transports cloned from the default.
	for name, client := range map[string]*http.Client{
		"default client": http.DefaultClient,
		"nil transport":  {},
		"early clone":    {Transport: earlyClone},
		"clone":          {Transport: http.DefaultTransport.(*http.Transport).Clone()},
	} {
		errGet := getWithTimeout(client, publicURL)
		var opErr *net.OpError
		if !errors.Is(errGet, ErrProxyRequired) || !errors.As(errGet, &opErr) || opErr.Op != "dial" {
			t.Errorf("%s: error = %v, want ErrProxyRequired as a dial error", name, errGet)
		}
	}
}

func TestRequireProxyAllowsProxyAndLoopback(t *testing.T) {
	SetRequireProxy(true)
	t.Cleanup(func() { SetRequireProxy(false) })

	var proxied string
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		proxied = r.URL.String()
	}))
	defer server.Close()

	if errGet := getWithTimeout(http.DefaultClient, server.URL); errGet != nil {
		t.Errorf("loopback request: %v", errGet)
	}
	transport, _, errBuild := BuildHTTPTransport(server.URL)
	if errBuild != nil {
		t.Fatal(errBuild)
	}
	defer transport.CloseIdleConnections()
	if errGet := getWithTimeout(&http.Client{Transport: transport}, publicURL); errGet != nil || proxied != publicURL {
		t.Errorf("proxied request: error = %v, proxy saw %q", errGet, proxied)
	}
}

func TestRequireProxyOffKeepsDirectConnections(t *testing.T) {
	SetRequireProxy(true)
	SetRequireProxy(false)
	if _, mode, errBuild := BuildHTTPTransport("direct"); errBuild != nil || mode != ModeDirect {
		t.Errorf("direct = %v, %v", mode, errBuild)
	}
	if errGet := getWithTimeout(http.DefaultClient, publicURL); errors.Is(errGet, ErrProxyRequired) {
		t.Errorf("request still blocked: %v", errGet)
	}
}
