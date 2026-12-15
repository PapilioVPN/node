// Package maint owns durable, host-local maintenance operations.
package maint

import (
	"encoding/hex"
	"errors"
	"regexp"
	"strings"
)

const Dir = "/var/lib/papiliovpn-node/maint"

type Kind string

const (
	Geodata Kind = "geodata"
	Xray    Kind = "xray"
	Node    Kind = "node"
)

type State string

const (
	Queued      State = "queued"
	Running     State = "running"
	Succeeded   State = "succeeded"
	Failed      State = "failed"
	Interrupted State = "interrupted"
)

var (
	ErrInput    = errors.New("invalid maintenance request")
	ErrConflict = errors.New("maintenance ID already has a different request")
	ErrBusy     = errors.New("a maintenance operation is already active")
	ErrMissing  = errors.New("maintenance operation not found")
	ErrRollback = errors.New("maintenance rollback could not be verified")
)

var versionPattern = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$`)

type Request struct {
	ID      string `json:"id"`
	Kind    Kind   `json:"kind"`
	GeoIP   string `json:"geoip,omitempty"`
	GeoSite string `json:"geosite,omitempty"`
	Binary  string `json:"binary,omitempty"`
	Bundle  string `json:"bundle,omitempty"`
	Version string `json:"version,omitempty"`
}

func hexValue(value string, length int) bool {
	if len(value) != length || strings.ToLower(value) != value {
		return false
	}
	_, err := hex.DecodeString(value)
	return err == nil
}

func (r Request) Validate() error {
	if !hexValue(r.ID, 32) {
		return ErrInput
	}
	switch r.Kind {
	case Geodata:
		if hexValue(r.GeoIP, 64) && hexValue(r.GeoSite, 64) && r.Binary == "" && r.Bundle == "" && r.Version == "" {
			return nil
		}
	case Xray:
		if r.GeoIP == "" && r.GeoSite == "" && hexValue(r.Binary, 64) && r.Bundle == "" && r.Version == "" {
			return nil
		}
	case Node:
		if r.GeoIP == "" && r.GeoSite == "" && r.Binary == "" && hexValue(r.Bundle, 64) &&
			len(r.Version) <= 48 && versionPattern.MatchString(r.Version) {
			return nil
		}
	}
	return ErrInput
}

type Result struct {
	NodeVersion string            `json:"node_version,omitempty"`
	CoreVersion string            `json:"core_version,omitempty"`
	SHA256      map[string]string `json:"sha256,omitempty"`
}

type Operation struct {
	Request Request `json:"request"`
	State   State   `json:"state"`
	Result  *Result `json:"result,omitempty"`
	Error   string  `json:"error,omitempty"`
}
