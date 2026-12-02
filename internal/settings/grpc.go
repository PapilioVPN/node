package settings

import "net/netip"

// GRPC describes the listener. An invalid zero Listen means gRPC was not configured.
type GRPC struct {
	Listen netip.AddrPort
}
