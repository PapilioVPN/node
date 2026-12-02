package grpc

import (
	"context"
	"errors"

	v1 "github.com/PapilioVPN/node/internal/host/bridge/grpc/proto/v1"
	"github.com/PapilioVPN/node/internal/host/domain"
	"github.com/PapilioVPN/node/internal/host/services"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type stats struct {
	v1.UnimplementedNodeServiceServer
	get    func(context.Context) (domain.Stats, error)
	permit func(context.Context) bool
}

func Register(reg grpc.ServiceRegistrar, get func(context.Context) (domain.Stats, error), permit func(context.Context) bool) {
	v1.RegisterNodeServiceServer(reg, stats{get: get, permit: permit})
}

func (s stats) GetSystemStats(ctx context.Context, _ *v1.Empty) (*v1.SystemStatsResponse, error) {
	if !s.permit(ctx) {
		return nil, status.Error(codes.PermissionDenied, "operation not permitted")
	}
	latest, err := s.get(ctx)
	switch {
	case errors.Is(err, services.ErrNoBackend), errors.Is(err, services.ErrBackendStopped):
		return nil, status.Error(codes.Unavailable, err.Error())
	case err != nil:
		return nil, status.Error(codes.Internal, "read system stats")
	}
	return &v1.SystemStatsResponse{
		MemTotal:               latest.MemTotal,
		MemUsed:                latest.MemUsed,
		CpuCores:               latest.CPUCores,
		CpuUsage:               latest.CPUUsage,
		IncomingBandwidthSpeed: latest.Incoming,
		OutgoingBandwidthSpeed: latest.Outgoing,
		Uptime:                 latest.Uptime,
	}, nil
}
