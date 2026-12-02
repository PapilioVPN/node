package main

import (
	"net/netip"
	"strings"
	"testing"
)

func TestLoadHTTPListen(t *testing.T) {
	for _, address := range []string{"127.0.0.1:8080", "[::1]:8080"} {
		cfg, err := loadConfig(writeConfig(t, "http:\n  listen: '"+address+"'\n"))
		if err != nil {
			t.Fatalf("loadConfig(%q): %v", address, err)
		}
		if want := netip.MustParseAddrPort(address); cfg.HTTP.Listen != want {
			t.Errorf("HTTP listener = %v, want %v", cfg.HTTP.Listen, want)
		}
	}
}

func TestLoadRejectsInvalidHTTPListen(t *testing.T) {
	for _, value := range []string{"", "null", "''", "localhost:8080", "127.0.0.1:0", "127.0.0.1:65536", "0.0.0.0:8080", "'[::]:8080'"} {
		t.Run(value, func(t *testing.T) {
			cfg, err := loadConfig(writeConfig(t, "http:\n  listen: "+value+"\n"))
			if err == nil || !strings.Contains(err.Error(), "http.listen") {
				t.Fatalf("error = %v, want an http.listen error", err)
			}
			if cfg.HTTP.Listen.IsValid() {
				t.Errorf("returned a listener on failure: %v", cfg.HTTP.Listen)
			}
		})
	}
}
