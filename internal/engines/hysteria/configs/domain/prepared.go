package domain

import (
	"net/netip"
)

type Prepared struct {
	StatsAddress netip.AddrPort
	StatsSecret  string
}
