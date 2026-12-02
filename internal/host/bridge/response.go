package bridge

import (
	v1 "github.com/PapilioVPN/node/internal/host/bridge/grpc/proto/v1"
	"github.com/PapilioVPN/node/internal/host/domain"
)

// Response projects the same v1 result for gRPC and HTTP.
func Response(s domain.Stats) *v1.SystemStatsResponse {
	return &v1.SystemStatsResponse{
		MemTotal:               s.MemTotal,
		MemUsed:                s.MemUsed,
		CpuCores:               s.CPUCores,
		CpuUsage:               s.CPUUsage,
		IncomingBandwidthSpeed: s.Incoming,
		OutgoingBandwidthSpeed: s.Outgoing,
		Uptime:                 s.Uptime,
	}
}
