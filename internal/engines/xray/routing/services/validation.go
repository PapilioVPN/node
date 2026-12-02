package services

import (
	"net/netip"
	"unicode/utf8"

	"github.com/PapilioVPN/node/internal/engines/xray/routing/domain"
)

func validProbe(p domain.RouteProbe) bool {
	switch p.Network {
	case "", "tcp", "udp", "unix":
	default:
		return false
	}
	if p.TargetIP.Zone() != "" || (p.TargetIP.IsValid() && len(p.TargetIPs) != 0) ||
		p.TargetPort > 65535 || p.SourcePort > 65535 || p.LocalPort > 65535 ||
		p.VLESSRoute > 65535 || len(p.Attributes) > 32 || len(p.FieldSelectors) > domain.MaxProbeSelectors {
		return false
	}
	for _, list := range [...][]netip.Addr{p.SourceIPs, p.TargetIPs, p.LocalIPs} {
		if len(list) > domain.MaxProbeIPs {
			return false
		}
		for _, ip := range list {
			if !ip.IsValid() || ip.Zone() != "" {
				return false
			}
		}
	}
	size := 0
	for _, selector := range p.FieldSelectors {
		size += len(selector)
		if size > domain.MaxProbeSelectSize || !utf8.ValidString(selector) {
			return false
		}
	}
	for _, value := range [...]string{p.InboundTag, p.TargetDomain, p.Protocol, p.User} {
		if !validTag(value) {
			return false
		}
	}
	size = 0
	for key, value := range p.Attributes {
		if !validTag(key) || !validTag(value) {
			return false
		}
		size += len(key) + len(value)
	}
	return size <= 16<<10
}

func validTag(value string) bool { return len(value) <= domain.MaxTagBytes && utf8.ValidString(value) }
