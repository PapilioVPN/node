package grpcapi

import (
	"context"

	"github.com/PapilioVPN/node/v2/internal/engines"
	"github.com/PapilioVPN/node/v2/internal/grpcapi/nodev1"
	"github.com/PapilioVPN/node/v2/internal/hostinfo"
	"github.com/PapilioVPN/node/v2/internal/hoststats"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
)

type service struct {
	nodev1.UnimplementedHostServer
	sampler *hoststats.Sampler
	manager *engines.Manager
	version string
}

func Register(server *grpc.Server, sampler *hoststats.Sampler, manager *engines.Manager, version string) {
	nodev1.RegisterHostServer(server, &service{sampler: sampler, manager: manager, version: version})
}

func (s *service) Health(_ context.Context, _ *emptypb.Empty) (*nodev1.HealthResponse, error) {
	return nodev1.EncodeHealth(s.sampler.Health(s.version)), nil
}

func (s *service) Stats(_ context.Context, _ *emptypb.Empty) (*nodev1.StatsResponse, error) {
	return nodev1.EncodeStats(s.sampler.Latest()), nil
}

func (s *service) Info(ctx context.Context, _ *emptypb.Empty) (*nodev1.InfoResponse, error) {
	return nodev1.EncodeInfo(hostinfo.Read(ctx, s.version)), nil
}

func (s *service) Engines(ctx context.Context, _ *emptypb.Empty) (*nodev1.EnginesResponse, error) {
	return nodev1.EncodeEngines(s.manager.Status(ctx)), nil
}
