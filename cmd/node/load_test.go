package main

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const validConfig = "node:\n  id: Edge-01\n"

func TestLoad(t *testing.T) {
	cfg, err := loadConfig(writeConfig(t, validConfig))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Node.ID != "Edge-01" {
		t.Errorf("node ID = %q, want Edge-01", cfg.Node.ID)
	}
}

func TestLoadWithoutNodeID(t *testing.T) {
	for _, data := range []string{"{}\n", "node: {}\n"} {
		cfg, err := loadConfig(writeConfig(t, data))
		if err != nil {
			t.Fatalf("loadConfig(%q): %v", data, err)
		}
		if cfg.Node.ID != "" {
			t.Errorf("loadConfig(%q) returned an ID when none was configured: %q", data, cfg.Node.ID)
		}
	}
}

func TestLoadRejectsInvalidConfig(t *testing.T) {
	for _, tt := range []struct {
		name string
		yaml string
		want string
	}{
		{name: "empty", yaml: "# empty\n", want: "empty"},
		{name: "syntax", yaml: "node: [\n", want: "invalid YAML"},
		{name: "unknown_field", yaml: validConfig + "  typo: true\n", want: "invalid YAML"},
		{name: "duplicate_id", yaml: validConfig + "  id: other\n", want: "invalid YAML"},
		{name: "second_document", yaml: validConfig + "---\nnull\n", want: "exactly one"},
		{name: "malformed_tail", yaml: validConfig + "---\n[\n", want: "invalid YAML"},
		{name: "null_document", yaml: "null\n", want: "YAML mapping"},
		{name: "null_id", yaml: "node: {id: null}\n", want: "YAML string"},
		{name: "empty_id", yaml: "node: {id: ''}\n", want: "node.id must not be empty"},
		{name: "numeric_id", yaml: "node: {id: 42}\n", want: "YAML string"},
		{name: "map_id", yaml: "node: {id: {a: b}}\n", want: "YAML string"},
		{name: "whitespace_id", yaml: "node: {id: 'edge 01'}\n", want: "node.id"},
		{name: "control_in_id", yaml: "node: {id: \"edge\\x00\"}\n", want: "node.id"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := loadConfig(writeConfig(t, tt.yaml))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %v, want %q", err, tt.want)
			}
			if !reflect.ValueOf(cfg).IsZero() {
				t.Errorf("returned partial config: %+v", cfg)
			}
		})
	}
}

func TestLoadSizeLimit(t *testing.T) {
	const limit = 1 << 20
	atLimit := validConfig + "#" + strings.Repeat("x", limit-len(validConfig)-1)
	if _, err := loadConfig(writeConfig(t, atLimit)); err != nil {
		t.Fatalf("config at limit: %v", err)
	}
	if _, err := loadConfig(writeConfig(t, atLimit+"x")); err == nil || !strings.Contains(err.Error(), "1 MiB") {
		t.Fatalf("oversize error = %v, want size limit error", err)
	}
}

func TestLoadPreservesFileError(t *testing.T) {
	if _, err := loadConfig(filepath.Join(t.TempDir(), "missing.yml")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("missing file error = %v, want os.ErrNotExist", err)
	}
}

func writeConfig(t *testing.T, data string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yml")
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}
