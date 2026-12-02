package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckConfig(t *testing.T) {
	for _, tt := range []struct {
		name   string
		yaml   string
		args   []string
		code   int
		stderr string
	}{
		{name: "valid", yaml: "node: {id: private-node-id}\n"},
		{name: "no_id", yaml: "{}\n"},
		{name: "null_id", yaml: "node: {id: null}\n", code: 1, stderr: "node.id must be a YAML string"},
		{name: "missing_tls_files", yaml: "tls: {cert_file: missing.pem, key_file: node.key, client_ca_file: ca.pem}\n", code: 1, stderr: "read tls.cert_file"},
		{name: "invalid", yaml: "node: private-config-content\n", code: 1, stderr: "invalid YAML"},
		{name: "extra_arg", yaml: "node: {id: private-node-id}\n", args: []string{"extra"}, code: 2, stderr: "unknown command"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "node.yml")
			if err := os.WriteFile(path, []byte(tt.yaml), 0o600); err != nil {
				t.Fatal(err)
			}
			var stdout, stderr bytes.Buffer
			args := append([]string{"check-config", "--config", path}, tt.args...)
			if got := run(args, &stdout, &stderr); got != tt.code {
				t.Fatalf("exit code = %d, want %d (stderr: %q)", got, tt.code, stderr.String())
			}
			if tt.code == 0 {
				if stdout.String() != "Configuration is valid.\n" || stderr.Len() != 0 {
					t.Errorf("unexpected stdout %q or stderr %q", stdout.String(), stderr.String())
				}
				return
			}
			if got := stderr.String(); !strings.Contains(got, tt.stderr) || strings.Contains(got, "private-config-content") {
				t.Errorf("unexpected stderr: %q", got)
			}
			if stdout.Len() != 0 {
				t.Errorf("unexpected stdout: %q", stdout.String())
			}
		})
	}
}

func TestCheckConfigDefaultPath(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.WriteFile("config.yml", []byte("node: {id: test-node}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if got := run([]string{"check-config"}, &stdout, &stderr); got != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr: %q)", got, stderr.String())
	}
	if stdout.String() != "Configuration is valid.\n" || stderr.Len() != 0 {
		t.Errorf("unexpected stdout %q or stderr %q", stdout.String(), stderr.String())
	}
}
