package domain

import (
	"net/netip"
	"time"
)

type Activity struct {
	Active     bool
	LastActive time.Time
	Endpoint   netip.Addr
}
