package main

import (
	"context"

	hostgrpc "github.com/PapilioVPN/node/internal/host/bridge/grpc"
	v1 "github.com/PapilioVPN/node/internal/host/bridge/grpc/proto/v1"
)

// nodeStats binds the two owners to PasarGuard's single wire service.
type nodeStats struct {
	hostgrpc.Stats
	backend func(context.Context, *v1.Empty) (*v1.BackendStatsResponse, error)
}

func (s nodeStats) GetBackendStats(ctx context.Context, request *v1.Empty) (*v1.BackendStatsResponse, error) {
	return s.backend(ctx, request)
}
