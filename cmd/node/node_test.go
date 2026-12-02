package main

import (
	"strings"
	"testing"
	"time"
)

func TestLoadShutdownTimeout(t *testing.T) {
	for _, tt := range []struct {
		yaml string
		want time.Duration
	}{
		{"{}\n", 2 * time.Second},
		{"node: {shutdown_timeout: 750ms}\n", 750 * time.Millisecond},
	} {
		cfg, err := loadConfig(writeConfig(t, tt.yaml))
		if err != nil {
			t.Fatal(err)
		}
		if got := cfg.Node.ShutdownTimeout; got != tt.want {
			t.Errorf("shutdown timeout = %v, want %v", got, tt.want)
		}
	}
}

func TestLoadRejectsInvalidShutdownTimeout(t *testing.T) {
	for _, value := range []string{"null", "''", "0s", "-1s", "5", "bad"} {
		t.Run(value, func(t *testing.T) {
			_, err := loadConfig(writeConfig(t, "node: {shutdown_timeout: "+value+"}\n"))
			if err == nil || !strings.Contains(err.Error(), "node.shutdown_timeout") {
				t.Fatalf("error = %v, want a node.shutdown_timeout error", err)
			}
		})
	}
}
