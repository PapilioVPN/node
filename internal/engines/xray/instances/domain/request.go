package domain

import (
	"github.com/PapilioVPN/node/internal/engines/xray/accounts/domain"
)

type StartRequest struct {
	ID               string
	ConfigJSON       []byte // nil selects the configured file
	InitialUsers     []InboundUsers
	ExcludedInbounds []string
	KeepAliveSeconds *uint32 // nil preserves the current interval, zero disables it
}

type InboundUsers = domain.InboundSnapshot
