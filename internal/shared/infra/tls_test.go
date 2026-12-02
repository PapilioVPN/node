package infra

import (
	"crypto/tls"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PapilioVPN/node/internal/settings"
	"github.com/PapilioVPN/node/internal/testutil"
)

func TestLoadTLS(t *testing.T) {
	if security, err := LoadTLS(nil); security != nil || err != nil {
		t.Fatalf("LoadTLS(nil) = %v, %v, want no TLS", security, err)
	}
	pki := testutil.NewPKI(t)
	security, err := LoadTLS(&pki.Files)
	if err != nil {
		t.Fatal(err)
	}
	if security.MinVersion != tls.VersionTLS13 || security.ClientAuth != tls.RequireAndVerifyClientCert || security.ClientCAs == nil {
		t.Error("server did not enforce mutual TLS 1.3 with explicit roots")
	}
}

func TestLoadTLSRejectsInvalidFiles(t *testing.T) {
	pki, other := testutil.NewPKI(t), testutil.NewPKI(t)
	for _, tt := range []struct {
		name   string
		update func(*settings.TLS)
		want   string
	}{
		{"wrong_key", func(files *settings.TLS) { files.KeyFile = other.Files.KeyFile }, "certificate and key"},
		{"invalid_ca", func(files *settings.TLS) { files.ClientCAFile = pki.Files.KeyFile }, "no valid certificates"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			files := pki.Files
			tt.update(&files)
			security, err := LoadTLS(&files)
			if security != nil || err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("LoadTLS error = %v, want %q", err, tt.want)
			}
		})
	}
	files := pki.Files
	files.CertFile = filepath.Join(t.TempDir(), "missing.pem")
	if _, err := LoadTLS(&files); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("load error = %v, want os.ErrNotExist", err)
	}
	if err := os.WriteFile(files.CertFile, make([]byte, maxPEMBytes+1), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadTLS(&files); err == nil || !strings.Contains(err.Error(), "1 MiB") {
		t.Errorf("oversize error = %v, want 1 MiB limit", err)
	}
}
