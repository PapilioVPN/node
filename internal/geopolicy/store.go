package geopolicy

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
)

const DefaultDir = "/var/lib/papiliovpn-node/geoip"

var ErrInvalidRequest = errors.New("invalid GeoIP request")

type Selection struct {
	Interfaces []string `json:"interfaces"`
	SHA256     string   `json:"sha256"`
	Group      string   `json:"group"`
}

func BlockStored(ctx context.Context, dir string, selection Selection) ([]Status, error) {
	digest := strings.ToLower(selection.SHA256)
	hash, err := hex.DecodeString(digest)
	if err != nil || len(hash) != sha256.Size {
		return nil, fmt.Errorf("%w: provide a SHA-256 digest", ErrInvalidRequest)
	}
	return Block(ctx, Request{
		Interfaces: selection.Interfaces,
		File:       filepath.Join(dir, digest+".dat"),
		SHA256:     digest,
		Group:      selection.Group,
	})
}
