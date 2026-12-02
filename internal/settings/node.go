package settings

import (
	"errors"
	"strings"
	"unicode"

	"go.yaml.in/yaml/v3"
)

// Node contains the settings that identify this Node.
type Node struct {
	ID ID `yaml:"id"`
}

// ID is the configured Node identifier, preserved exactly as supplied.
type ID string

var errIDType = errors.New("node.id must be a YAML string")

// UnmarshalYAML prevents YAML scalars of other types from becoming identifiers.
func (id *ID) UnmarshalYAML(value *yaml.Node) error {
	if value.Kind != yaml.ScalarNode || value.ShortTag() != "!!str" {
		return errIDType
	}
	*id = ID(value.Value)
	return nil
}

func (n Node) validate() error {
	if n.ID == "" {
		return errors.New("node.id is required")
	}
	if strings.ContainsFunc(string(n.ID), func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsControl(r)
	}) {
		return errors.New("node.id must not contain whitespace or control characters")
	}
	return nil
}
