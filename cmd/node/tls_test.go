package main

import (
	"github.com/PapilioVPN/node/internal/server"
	"path/filepath"
	"strings"
	"testing"
)

const tlsConfig = "tls: {cert_file: node.pem, key_file: node.key, client_ca_file: core-ca.pem}\n"

func TestLoadTLS(t *testing.T) {
	path := writeConfig(t, tlsConfig+"http: {listen: '192.0.2.10:8080'}\ngrpc: {listen: '[::]:9090'}\n")
	cfg, err := loadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Dir(path)
	want := server.TLS{
		CertFile:     filepath.Join(dir, "node.pem"),
		KeyFile:      filepath.Join(dir, "node.key"),
		ClientCAFile: filepath.Join(dir, "core-ca.pem"),
	}
	if cfg.TLS == nil || *cfg.TLS != want {
		t.Errorf("TLS file paths = %+v, want %+v", cfg.TLS, want)
	}
	if !cfg.HTTP.Listen.IsValid() || !cfg.GRPC.Listen.IsValid() {
		t.Error("TLS listeners were not accepted")
	}
}

func TestLoadRejectsIncompleteTLS(t *testing.T) {
	for _, value := range []string{
		"{}", "{cert_file: node.pem, key_file: node.key}",
		"{cert_file: node.pem, client_ca_file: core-ca.pem}",
		"{key_file: node.key, client_ca_file: core-ca.pem}",
		"{cert_file: ' ', key_file: node.key, client_ca_file: core-ca.pem}",
		"{cert_file: 17, key_file: node.key, client_ca_file: core-ca.pem}",
		"{cert_file: node.pem, key_file: node.key, client_ca_file: core-ca.pem, typo: true}",
	} {
		t.Run(value, func(t *testing.T) {
			cfg, err := loadConfig(writeConfig(t, "tls: "+value+"\n"))
			if err == nil || cfg.TLS != nil {
				t.Errorf("got TLS settings %+v and error %v, want rejection", cfg.TLS, err)
			}
			if err != nil && strings.Contains(err.Error(), "node.key") {
				t.Errorf("diagnostic exposed configuration values: %v", err)
			}
		})
	}
}
