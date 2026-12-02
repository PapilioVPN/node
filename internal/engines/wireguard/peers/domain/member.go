package domain

import (
	"net/netip"
)

type Member struct {
	PublicKey  [32]byte
	AllowedIPs []netip.Prefix
}
