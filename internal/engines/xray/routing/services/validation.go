package services

import (
	"github.com/PapilioVPN/node/internal/engines/xray/routing/domain"
	"unicode/utf8"
)

func validProbe(p domain.RouteProbe) bool {
	switch p.Network {
	case "", "tcp", "udp":
	default:
		return false
	}
	if p.TargetIP.Zone() != "" || p.TargetPort > 65535 || len(p.Attributes) > 32 {
		return false
	}
	for _, value := range [...]string{p.InboundTag, p.TargetDomain, p.Protocol, p.User} {
		if !validTag(value) {
			return false
		}
	}
	size := 0
	for key, value := range p.Attributes {
		if !validTag(key) || !validTag(value) {
			return false
		}
		size += len(key) + len(value)
	}
	return size <= 16<<10
}

func validTag(value string) bool { return len(value) <= domain.MaxTagBytes && utf8.ValidString(value) }
