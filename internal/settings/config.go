// Package settings loads and validates Node's local configuration.
package settings

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"

	"go.yaml.in/yaml/v3"
)

// DefaultPath is the configuration path relative to the working directory.
const DefaultPath = "config.yml"

const maxBytes = 1 << 20

// Config contains the process settings from a single YAML document.
type Config struct {
	Node Node `yaml:"node"`
}

// Load reads and validates the selected configuration file.
func Load(path string) (Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return Config{}, fmt.Errorf("open config: %w", err)
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, maxBytes+1))
	if err != nil {
		return Config{}, fmt.Errorf("read config: %w", err)
	}
	if len(data) > maxBytes {
		return Config{}, errors.New("config exceeds 1 MiB")
	}

	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	var cfg Config
	if err := decoder.Decode(&cfg); err != nil {
		switch {
		case errors.Is(err, io.EOF):
			return Config{}, errors.New("config is empty")
		case errors.Is(err, errIDType):
			return Config{}, errIDType
		default:
			return Config{}, parseError{err}
		}
	}
	var extra yaml.Node
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		if err != nil {
			return Config{}, parseError{err}
		}
		return Config{}, errors.New("config must contain exactly one YAML document")
	}
	if err := cfg.Node.validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// The decoder's diagnostics can include values from the configuration.
type parseError struct{ cause error }

func (e parseError) Error() string {
	return "invalid YAML configuration (check syntax, duplicate or unknown fields, and value types)"
}

func (e parseError) Unwrap() error { return e.cause }
