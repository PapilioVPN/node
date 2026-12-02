package settings

import (
	"errors"
	"strings"
	"unicode"

	"go.yaml.in/yaml/v3"
)

// Node contains the settings that identify this Node.
type Node struct {
	ID ID
}

// ID is the configured Node identifier. The empty value means it is not configured.
type ID string

type nodeFile struct {
	ID yaml.Node `yaml:"id"`
}

func (n nodeFile) settings() (Node, error) {
	if n.ID.Kind == 0 {
		return Node{}, nil
	}
	if n.ID.Kind != yaml.ScalarNode || n.ID.ShortTag() != "!!str" {
		return Node{}, errors.New("node.id must be a YAML string")
	}
	if n.ID.Value == "" {
		return Node{}, errors.New("node.id must not be empty")
	}
	if strings.ContainsFunc(n.ID.Value, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsControl(r)
	}) {
		return Node{}, errors.New("node.id must not contain whitespace or control characters")
	}
	return Node{ID: ID(n.ID.Value)}, nil
}
