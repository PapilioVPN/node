package domain

import "net/netip"

type RouteProbe struct {
	InboundTag     string
	Network        string
	TargetIP       netip.Addr
	TargetPort     uint32
	TargetDomain   string
	Protocol       string
	User           string
	Attributes     map[string]string
	FieldSelectors []string // nil selects the legacy outbound fields.
	PublishResult  bool
	SourceIPs      []netip.Addr
	TargetIPs      []netip.Addr
	LocalIPs       []netip.Addr
	SourcePort     uint32
	LocalPort      uint32
	VLESSRoute     uint32
}
