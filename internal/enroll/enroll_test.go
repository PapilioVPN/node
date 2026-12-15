//go:build linux

package enroll

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadToken(t *testing.T) {
	token := strings.Repeat("a", 43)
	tests := []struct {
		name string
		data string
		mode os.FileMode
		ok   bool
	}{
		{name: "private token file", data: token + "\n", mode: 0600, ok: true},
		{name: "shared token file is rejected", data: token, mode: 0644},
		{name: "short token is rejected", data: "short", mode: 0600},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "token")
			if err := os.WriteFile(path, []byte(tt.data), tt.mode); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(path, tt.mode); err != nil {
				t.Fatal(err)
			}
			got, err := readToken(path)
			if (err == nil) != tt.ok {
				t.Fatalf("readToken() error = %v, want success %t", err, tt.ok)
			}
			if tt.ok && got != token {
				t.Fatal("readToken() did not return the file's token")
			}
		})
	}
}
