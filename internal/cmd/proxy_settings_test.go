package cmd

import (
	"strings"
	"testing"

	"github.com/router-for-me/CLIProxyAPI/v8/internal/config"
)

func TestValidateProxySettings(t *testing.T) {
	for _, valid := range []string{"", "direct", "http://127.0.0.1:7897", "socks5://127.0.0.1:7897"} {
		cfg := &config.Config{}
		cfg.ProxyURL = valid
		if errProxy := ValidateProxySettings(cfg); errProxy != nil {
			t.Errorf("proxy %q: unexpected error %v", valid, errProxy)
		}
	}

	for proxyURL, wantValid := range map[string]bool{"": false, " ": false, "direct": false, "http://127.0.0.1:7897": true} {
		cfg := &config.Config{}
		cfg.RequireProxy = true
		cfg.ProxyURL = proxyURL
		if errProxy := ValidateProxySettings(cfg); (errProxy == nil) != wantValid {
			t.Errorf("require-proxy with proxy %q: error = %v, want valid %v", proxyURL, errProxy, wantValid)
		}
	}
	direct := &config.Config{ClaudeKey: []config.ClaudeKey{{ProxyURL: "direct"}}}
	direct.RequireProxy = true
	direct.ProxyURL = "http://127.0.0.1:7897"
	if errProxy := ValidateProxySettings(direct); errProxy == nil || !strings.Contains(errProxy.Error(), "api-keys.claude[0].proxy-url") {
		t.Errorf("require-proxy with a direct key: error = %v", errProxy)
	}

	cfg := &config.Config{ClaudeKey: []config.ClaudeKey{{BaseURL: "not a url", ProxyURL: "ftp://user:hunter2@127.0.0.1:1"}}}
	cfg.ProxyURL = "127.0.0.1:7897"
	errProxy := ValidateProxySettings(cfg)
	if errProxy == nil {
		t.Fatal("expected malformed proxy settings to be rejected")
	}
	message := errProxy.Error()
	for _, field := range []string{"requests.proxy-url", "api-keys.claude[0].proxy-url"} {
		if !strings.Contains(message, field) {
			t.Errorf("error %q does not name %s", message, field)
		}
	}
	if strings.Contains(message, "hunter2") || strings.Contains(message, "base-url") {
		t.Errorf("error %q leaks credentials or reports unrelated settings", message)
	}
}
