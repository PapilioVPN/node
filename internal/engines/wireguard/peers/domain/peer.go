package domain

import (
	"net/netip"
)

type Input struct {
	PublicKey    []byte   `json:"public_key"`
	PresharedKey []byte   `json:"preshared_key"`
	AllowedIPs   []string `json:"allowed_ips"`
}

type Peer struct {
	PublicKey    [32]byte
	PresharedKey [32]byte
	AllowedIPs   []netip.Prefix
}

type Result struct {
	Added   uint32 `json:"added"`
	Updated uint32 `json:"updated"`
	Removed uint32 `json:"removed"`
}

type Change struct {
	Peer
	Remove            bool
	ReplaceAllowedIPs bool
	SetPresharedKey   bool
}
