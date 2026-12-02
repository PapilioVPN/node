package domain

import (
	"net/netip"
	"time"
)

type LinkTrafficSample struct {
	Counters
	Index int
	Alias string
}

type PeerTrafficSample struct {
	Counters
	LinkIndex uint32
}

type Counters struct {
	RXBytes uint64
	TXBytes uint64
}

type PeerStats struct {
	PublicKey [32]byte
	Counters
	LastHandshake time.Time
	EndpointIP    netip.Addr
}
