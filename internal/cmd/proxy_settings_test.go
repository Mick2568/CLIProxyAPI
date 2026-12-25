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
