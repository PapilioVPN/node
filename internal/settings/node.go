package settings

import (
	"errors"
	"strings"
	"time"
	"unicode"

	"go.yaml.in/yaml/v3"
)

// Node contains the settings for the Node process.
type Node struct {
	ID              ID
	ShutdownTimeout time.Duration
}

// ID is the configured Node identifier. The empty value means it is not configured.
type ID string

type nodeFile struct {
	ID              yaml.Node `yaml:"id"`
	ShutdownTimeout yaml.Node `yaml:"shutdown_timeout"`
}

func (n nodeFile) settings() (Node, error) {
	id, err := n.id()
	if err != nil {
		return Node{}, err
	}
	timeout := 2 * time.Second
	if n.ShutdownTimeout.Kind != 0 {
		if n.ShutdownTimeout.Kind != yaml.ScalarNode || n.ShutdownTimeout.ShortTag() != "!!str" {
			return Node{}, errors.New("node.shutdown_timeout must be a positive duration such as 2s")
		}
		timeout, err = time.ParseDuration(n.ShutdownTimeout.Value)
		if err != nil || timeout <= 0 {
			return Node{}, errors.New("node.shutdown_timeout must be a positive duration such as 2s")
		}
	}
	return Node{ID: id, ShutdownTimeout: timeout}, nil
}

func (n nodeFile) id() (ID, error) {
	if n.ID.Kind == 0 {
		return "", nil
	}
	if n.ID.Kind != yaml.ScalarNode || n.ID.ShortTag() != "!!str" {
		return "", errors.New("node.id must be a YAML string")
	}
	if n.ID.Value == "" {
		return "", errors.New("node.id must not be empty")
	}
	if strings.ContainsFunc(n.ID.Value, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsControl(r)
	}) {
		return "", errors.New("node.id must not contain whitespace or control characters")
	}
	return ID(n.ID.Value), nil
}
