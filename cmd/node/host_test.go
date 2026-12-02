package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadXraySocket(t *testing.T) {
	path := writeConfig(t, "host: {xray_socket: run/xray.sock}\n")
	cfg, err := loadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(filepath.Dir(path), "run/xray.sock"); cfg.XraySocket != want {
		t.Fatalf("socket = %q, want %q", cfg.XraySocket, want)
	}
	for _, value := range []string{"{}", "{xray_socket: 42}", "{xray_socket: null}", "{xray_socket: ''}", "{xray_socket: '/" + strings.Repeat("x", 107) + "'}"} {
		if _, err := loadConfig(writeConfig(t, "host: "+value+"\n")); err == nil {
			t.Errorf("host: %s was unexpectedly accepted", value)
		}
	}
}
