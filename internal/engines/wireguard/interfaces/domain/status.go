package domain

import (
	"net/netip"
	"time"
)

type Interface struct {
	Name               string
	MTU                uint32
	Up                 bool
	Index              int
	Alias              string
	AppliedSHA256      string
	Configuration      *Configuration
	KeepAliveExpiresAt time.Time
	Recreated          bool
	Versions           Versions
}

type Versions struct {
	Node   string
	Kernel string
	Tools  string
}

type Configuration struct {
	PublicKey  [32]byte
	ListenPort uint16
	Addresses  []netip.Prefix
}
