package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestVersion(t *testing.T) {
	var out bytes.Buffer
	if code := run(t.Context(), []string{"--version"}, &out, io.Discard); code != 0 || out.String() != version+"\n" {
		t.Fatalf("version exit %d: %s", code, &out)
	}
}

func TestInstallXrayCommand(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "input")
	data := []byte("controlled artifact")
	if err := os.WriteFile(input, data, 0600); err != nil {
		t.Fatal(err)
	}
	sum := fmt.Sprintf("%x", sha256.Sum256(data))
	dest := filepath.Join(dir, "release")
	args := []string{"install-xray", "--dest", dest, "--xray-node", input, "--xray-node-sha256", sum,
		"--xray", input, "--xray-sha256", "invalid"}
	var out, stderr bytes.Buffer
	if code := run(t.Context(), args, &out, &stderr); code != 2 || out.Len() != 0 || stderr.Len() == 0 {
		t.Fatalf("bad digest exit %d, stdout %q, stderr %q", code, &out, &stderr)
	}
	if _, err := os.Stat(dest); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("invalid input created a destination: %v", err)
	}
	args[len(args)-1] = sum
	stderr.Reset()
	if code := run(t.Context(), args, &out, &stderr); code != 0 || stderr.Len() != 0 {
		t.Fatalf("install exit %d, stderr %q", code, &stderr)
	}
	var result map[string]string
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result["xray_node"] != filepath.Join(dest, "bin", "xray-node") ||
		result["xray"] != filepath.Join(dest, "bin", "xray") {
		t.Fatalf("unexpected result: %v", result)
	}
}
