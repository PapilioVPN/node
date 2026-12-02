package main

import (
	"context"

	hostgrpc "github.com/PapilioVPN/node/internal/host/bridge/grpc"
	v1 "github.com/PapilioVPN/node/internal/host/bridge/grpc/proto/v1"
	"github.com/PapilioVPN/node/internal/server"
)

// nodeStats binds the two owners to PasarGuard's single wire service.
type nodeStats struct {
	hostgrpc.Stats
	backend func(context.Context, *v1.Empty) (*v1.BackendStatsResponse, error)
	traffic func(context.Context, *v1.StatRequest) (*v1.StatResponse, error)
}

func (s nodeStats) GetBackendStats(ctx context.Context, request *v1.Empty) (*v1.BackendStatsResponse, error) {
	return s.backend(ctx, request)
}

func (s nodeStats) GetStats(ctx context.Context, request *v1.StatRequest) (*v1.StatResponse, error) {
	return s.traffic(ctx, request)
}

func trafficGrant(reset bool) server.Operation {
	if reset {
		return server.TrafficReset
	}
	return server.TrafficRead
}
