package domain

import "net/netip"

type RouteSelection struct {
	OutboundTag       string
	OutboundGroupTags []string
	InboundTag        string
	Network           string
	TargetDomain      string
	Protocol          string
	User              string
	Attributes        map[string]string
	SourceIPs         []netip.Addr
	TargetIPs         []netip.Addr
	LocalIPs          []netip.Addr
	SourcePort        uint32
	TargetPort        uint32
	LocalPort         uint32
}
