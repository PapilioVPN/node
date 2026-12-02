package main

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/PapilioVPN/node/internal/server"
	"github.com/go-playground/validator/v10"
	"go.yaml.in/yaml/v3"
)

// TLSFile describes the three TLS paths as provided by configuration.
type TLSFile struct {
	CertFile     tlsPath `yaml:"cert_file" validate:"required"`
	KeyFile      tlsPath `yaml:"key_file" validate:"required"`
	ClientCAFile tlsPath `yaml:"client_ca_file" validate:"required"`
}

var fields = validator.New(validator.WithRequiredStructEnabled())

type tlsPath string

func (p *tlsPath) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind != yaml.ScalarNode || node.ShortTag() != "!!str" || strings.ContainsRune(node.Value, 0) {
		return errors.New("TLS paths must be strings without NUL characters")
	}
	if strings.TrimSpace(node.Value) != "" {
		*p = tlsPath(node.Value)
	}
	return nil
}

// Resolve validates paths relative to the selected configuration file.
func (f *TLSFile) Resolve(configPath string) (*server.TLS, error) {
	if f == nil {
		return nil, nil
	}
	if err := fields.Struct(f); err != nil {
		return nil, fmt.Errorf("tls requires cert_file, key_file and client_ca_file: %w", err)
	}
	path, err := filepath.Abs(configPath)
	if err != nil {
		return nil, fmt.Errorf("resolve TLS paths: %w", err)
	}
	dir := filepath.Dir(path)
	return &server.TLS{
		CertFile:     f.CertFile.resolve(dir),
		KeyFile:      f.KeyFile.resolve(dir),
		ClientCAFile: f.ClientCAFile.resolve(dir),
	}, nil
}

func (p tlsPath) resolve(dir string) string {
	path := string(p)
	if filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(dir, path)
}
