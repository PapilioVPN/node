package main

import (
	"fmt"
	"net/netip"

	"go.yaml.in/yaml/v3"
)

// ListenFile is the configured address of an optional listener.
type ListenFile struct {
	Listen yaml.Node `yaml:"listen"`
}

// Address validates an IP endpoint under the transport security policy.
func (f *ListenFile) Address(field string, secure bool) (netip.AddrPort, error) {
	if f == nil {
		return netip.AddrPort{}, nil
	}
	if f.Listen.Kind != yaml.ScalarNode || f.Listen.ShortTag() != "!!str" {
		return netip.AddrPort{}, fmt.Errorf("%s must be an IP and port", field)
	}
	addr, err := netip.ParseAddrPort(f.Listen.Value)
	if err != nil || addr.Port() == 0 {
		return netip.AddrPort{}, fmt.Errorf("%s must be an IP and a nonzero port", field)
	}
	if addr.Addr().Zone() != "" {
		return netip.AddrPort{}, fmt.Errorf("%s must not include an address zone", field)
	}
	if !secure && !addr.Addr().IsLoopback() {
		return netip.AddrPort{}, fmt.Errorf("%s must be a loopback address without TLS", field)
	}
	return addr, nil
}
