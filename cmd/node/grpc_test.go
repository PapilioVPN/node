package main

import (
	"net/netip"
	"strings"
	"testing"
)

func TestLoadGRPCListen(t *testing.T) {
	cfg, err := loadConfig(writeConfig(t, "grpc:\n  listen: '[::1]:9090'\n"))
	if err != nil {
		t.Fatal(err)
	}
	if want := netip.MustParseAddrPort("[::1]:9090"); cfg.GRPC.Listen != want {
		t.Errorf("gRPC listener = %v, want %v", cfg.GRPC.Listen, want)
	}
	if cfg.HTTP.Listen.IsValid() {
		t.Errorf("unexpected HTTP listener: %v", cfg.HTTP.Listen)
	}
}

func TestLoadRejectsInvalidGRPCListen(t *testing.T) {
	for _, value := range []string{"", "null", "localhost:9090", "127.0.0.1:0", "0.0.0.0:9090"} {
		t.Run(value, func(t *testing.T) {
			cfg, err := loadConfig(writeConfig(t, "grpc:\n  listen: "+value+"\n"))
			if err == nil || !strings.Contains(err.Error(), "grpc.listen") {
				t.Fatalf("error = %v, want a grpc.listen error", err)
			}
			if cfg.GRPC.Listen.IsValid() {
				t.Errorf("returned a listener on failure: %v", cfg.GRPC.Listen)
			}
		})
	}
}
