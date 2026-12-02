package settings

import "net/netip"

// HTTP describes the listener. An invalid zero Listen means HTTP was not configured.
type HTTP struct {
	Listen netip.AddrPort
}
