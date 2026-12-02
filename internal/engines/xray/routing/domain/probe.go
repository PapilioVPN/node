package domain

import "net/netip"

type RouteProbe struct {
	InboundTag   string
	Network      string
	TargetIP     netip.Addr
	TargetPort   uint32
	TargetDomain string
	Protocol     string
	User         string
	Attributes   map[string]string
}
