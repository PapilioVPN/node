package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/netip"
	"os"

	"github.com/PapilioVPN/node/internal/server"
	"github.com/spf13/cobra"
	"go.yaml.in/yaml/v3"
)

func configCommand() *cobra.Command {
	var path string
	cmd := &cobra.Command{
		Use:   "check-config",
		Short: "Validate the Node configuration without starting Node",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := loadConfig(path)
			if err != nil {
				return err
			}
			if _, err := server.LoadTLS(cfg.TLS); err != nil {
				return err
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), "Configuration is valid.")
			return err
		},
	}
	cmd.Flags().StringVar(&path, "config", defaultPath, "Path to the Node configuration file")
	return cmd
}

// defaultPath is the configuration path relative to the working directory.
const defaultPath = "config.yml"

const maxBytes = 1 << 20

// Config contains the process settings from a single YAML document.
type Config struct {
	Node       Node
	HTTP       HTTP
	GRPC       GRPC
	TLS        *server.TLS
	Access     server.Policy
	XraySocket string
}

// HTTP and GRPC hold optional numeric listener endpoints.
type HTTP struct{ Listen netip.AddrPort }
type GRPC struct{ Listen netip.AddrPort }

type configFile struct {
	Node   nodeFile    `yaml:"node"`
	HTTP   *ListenFile `yaml:"http"`
	GRPC   *ListenFile `yaml:"grpc"`
	TLS    *TLSFile    `yaml:"tls"`
	Access *accessFile `yaml:"access"`
	Host   *hostFile   `yaml:"host"`
}

// loadConfig reads and validates the selected configuration file.
func loadConfig(path string) (Config, error) {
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
	var source *configFile
	if err := decoder.Decode(&source); err != nil {
		if errors.Is(err, io.EOF) {
			return Config{}, errors.New("config is empty")
		}
		return Config{}, parseError{err}
	}
	if source == nil {
		return Config{}, errors.New("config must be a YAML mapping")
	}
	var extra yaml.Node
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		if err != nil {
			return Config{}, parseError{err}
		}
		return Config{}, errors.New("config must contain exactly one YAML document")
	}
	node, err := source.Node.settings()
	if err != nil {
		return Config{}, err
	}
	security, err := source.TLS.Resolve(path)
	if err != nil {
		return Config{}, err
	}
	policy, err := source.Access.policy(security != nil)
	if err != nil {
		return Config{}, err
	}
	http, err := source.HTTP.Address("http.listen", security != nil)
	if err != nil {
		return Config{}, err
	}
	grpc, err := source.GRPC.Address("grpc.listen", security != nil)
	if err != nil {
		return Config{}, err
	}
	socket, err := source.Host.socket(path)
	if err != nil {
		return Config{}, err
	}
	return Config{Node: node, XraySocket: socket, HTTP: HTTP{Listen: http}, GRPC: GRPC{Listen: grpc}, TLS: security, Access: policy}, nil
}

// The decoder's diagnostics can include values from the configuration.
type parseError struct{ cause error }

func (e parseError) Error() string {
	return "invalid YAML configuration (check syntax, duplicate or unknown fields, and value types)"
}

func (e parseError) Unwrap() error { return e.cause }
