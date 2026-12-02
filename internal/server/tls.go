// Package server provides the Node listeners with TLS and controller access policy.
package server

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"os"
)

// TLS contains the files needed for mutual TLS on the configured listeners.
type TLS struct {
	CertFile     string
	KeyFile      string
	ClientCAFile string
}

const maxPEMBytes = 1 << 20

// LoadTLS loads the Node identity and explicit controller trust roots once.
// A nil configuration keeps the local plaintext listeners unchanged.
func LoadTLS(config *TLS) (*tls.Config, error) {
	if config == nil {
		return nil, nil
	}
	certPEM, err := readPEM(config.CertFile)
	if err != nil {
		return nil, fmt.Errorf("read tls.cert_file: %w", err)
	}
	keyPEM, err := readPEM(config.KeyFile)
	if err != nil {
		return nil, fmt.Errorf("read tls.key_file: %w", err)
	}
	pair, err := tls.X509KeyPair(certPEM, keyPEM)
	if err != nil {
		return nil, fmt.Errorf("load Node TLS certificate and key: %w", err)
	}
	caPEM, err := readPEM(config.ClientCAFile)
	if err != nil {
		return nil, fmt.Errorf("read tls.client_ca_file: %w", err)
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(caPEM) {
		return nil, errors.New("tls.client_ca_file contains no valid certificates")
	}
	return &tls.Config{
		MinVersion:   tls.VersionTLS13,
		Certificates: []tls.Certificate{pair},
		ClientAuth:   tls.RequireAndVerifyClientCert,
		ClientCAs:    pool,
	}, nil
}

func readPEM(path string) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxPEMBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxPEMBytes {
		return nil, errors.New("PEM file exceeds 1 MiB")
	}
	return data, nil
}
