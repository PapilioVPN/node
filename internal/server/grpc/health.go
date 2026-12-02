package grpc

import (
	"context"

	"github.com/PapilioVPN/node/internal/server"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"
)

var errDenied = status.Error(codes.PermissionDenied, "operation not permitted")

type healthGate struct {
	healthpb.UnimplementedHealthServer
	probe  *health.Server
	policy server.Policy
}

func (h healthGate) Check(ctx context.Context, request *healthpb.HealthCheckRequest) (*healthpb.HealthCheckResponse, error) {
	if !h.allows(ctx, server.HealthCheck) {
		return nil, errDenied
	}
	return h.probe.Check(ctx, request)
}

func (h healthGate) List(ctx context.Context, request *healthpb.HealthListRequest) (*healthpb.HealthListResponse, error) {
	if !h.allows(ctx, server.HealthList) {
		return nil, errDenied
	}
	return h.probe.List(ctx, request)
}

func (h healthGate) Watch(request *healthpb.HealthCheckRequest, stream healthpb.Health_WatchServer) error {
	if !h.allows(stream.Context(), server.HealthWatch) {
		return errDenied
	}
	return h.probe.Watch(request, stream)
}

func (h healthGate) allows(ctx context.Context, op server.Operation) bool {
	return AllowsGRPC(ctx, h.policy, op)
}
