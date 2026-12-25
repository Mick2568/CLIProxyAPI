package proxyutil

import (
	"errors"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
)

// ErrProxyRequired reports a connection that would have bypassed the proxy while
// require-proxy is on.
var ErrProxyRequired = errors.New("requests.require-proxy forbids direct connections")

var requireProxy atomic.Bool

// Installed at load time so that clients without an explicit transport, and every clone
// of the default one, consult require-proxy per request no matter when they were built.
func init() {
	if transport, ok := http.DefaultTransport.(*http.Transport); ok {
		transport.Proxy = ProxyFromEnvironment
	}
}

// SetRequireProxy makes missing and "direct" proxy settings unusable for the whole
// process. Call it once at startup: transports already built for an explicit "direct"
// setting keep connecting directly.
func SetRequireProxy(required bool) { requireProxy.Store(required) }

// ProxyRequired reports whether require-proxy is on, for traffic that cannot be proxied.
func ProxyRequired() bool { return requireProxy.Load() }

// ProxyFromEnvironment is http.ProxyFromEnvironment, except that it fails instead of
// choosing a direct connection while require-proxy is on. Loopback stays reachable.
func ProxyFromEnvironment(req *http.Request) (*url.URL, error) {
	proxyURL, errProxy := http.ProxyFromEnvironment(req)
	if errProxy != nil || proxyURL != nil || !requireProxy.Load() || isLoopbackHost(req.URL.Hostname()) {
		return proxyURL, errProxy
	}
	return nil, Blocked{Cause: ErrProxyRequired}.blockedError()
}

func isLoopbackHost(host string) bool {
	ip := net.ParseIP(host)
	return strings.EqualFold(host, "localhost") || ip != nil && ip.IsLoopback()
}
