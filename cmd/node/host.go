package main

import (
	"errors"
	"path/filepath"
	"strings"

	"go.yaml.in/yaml/v3"
)

type hostFile struct {
	XraySocket yaml.Node `yaml:"xray_socket"`
}

func (f *hostFile) socket(configPath string) (string, error) {
	if f == nil {
		return "", nil
	}
	if f.XraySocket.Kind != yaml.ScalarNode || f.XraySocket.ShortTag() != "!!str" ||
		strings.TrimSpace(f.XraySocket.Value) == "" || strings.ContainsRune(f.XraySocket.Value, 0) {
		return "", errors.New("host.xray_socket must be a non-empty local socket path")
	}
	path := f.XraySocket.Value
	if !filepath.IsAbs(path) {
		dir, err := filepath.Abs(filepath.Dir(configPath))
		if err != nil {
			return "", err
		}
		path = filepath.Join(dir, path)
	}
	path = filepath.Clean(path)
	// Linux leaves 107 bytes for a filesystem socket path and one for the NUL.
	if path == "/" || len(path) > 107 {
		return "", errors.New("host.xray_socket must be a local socket path of at most 107 bytes")
	}
	return path, nil
}
