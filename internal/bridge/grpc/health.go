package grpc

import (
	"context"

	"github.com/PapilioVPN/node/internal/access"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"
)

var errDenied = status.Error(codes.PermissionDenied, "operation not permitted")

type healthGate struct {
	healthpb.UnimplementedHealthServer
	probe  *health.Server
	policy access.Policy
}

func (h healthGate) Check(ctx context.Context, request *healthpb.HealthCheckRequest) (*healthpb.HealthCheckResponse, error) {
	if !h.allows(ctx, access.HealthCheck) {
		return nil, errDenied
	}
	return h.probe.Check(ctx, request)
}

func (h healthGate) List(ctx context.Context, request *healthpb.HealthListRequest) (*healthpb.HealthListResponse, error) {
	if !h.allows(ctx, access.HealthList) {
		return nil, errDenied
	}
	return h.probe.List(ctx, request)
}

func (h healthGate) Watch(request *healthpb.HealthCheckRequest, stream healthpb.Health_WatchServer) error {
	if !h.allows(stream.Context(), access.HealthWatch) {
		return errDenied
	}
	return h.probe.Watch(request, stream)
}

func (h healthGate) allows(ctx context.Context, op access.Operation) bool {
	return authorized(ctx, h.policy, op)
}

func authorized(ctx context.Context, policy access.Policy, op access.Operation) bool {
	client, ok := peer.FromContext(ctx)
	if !ok {
		return false
	}
	info, ok := client.AuthInfo.(credentials.TLSInfo)
	return ok && policy.Allows(info.State.VerifiedChains, op)
}
