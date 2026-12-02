package bridge

import (
	"context"
	"crypto/tls"
	"fmt"

	bridgerpc "github.com/PapilioVPN/go-bridge/api/grpc/server"
	"github.com/PapilioVPN/node/internal/settings"
	"github.com/PapilioVPN/node/internal/shared/utils"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/tap"
)

func NewReadiness() *health.Server {
	readiness := health.NewServer()
	readiness.SetServingStatus("", healthpb.HealthCheckResponse_NOT_SERVING)
	return readiness
}

func NewGRPCServer(config settings.Management, tlsConfig *tls.Config, readiness *health.Server, activity *utils.LastSeen, tapHandler tap.ServerInHandle) (*grpc.Server, error) {
	var options []grpc.ServerOption
	if tapHandler != nil {
		options = append(options, grpc.InTapHandle(tapHandler))
	}
	if activity != nil {
		// go-bridge registers the authentication interceptors before these.
		options = append(options,
			grpc.ChainUnaryInterceptor(func(ctx context.Context, request any, _ *grpc.UnaryServerInfo, next grpc.UnaryHandler) (any, error) {
				activity.Mark()
				defer activity.Mark()
				return next(ctx, request)
			}),
			grpc.ChainStreamInterceptor(func(service any, stream grpc.ServerStream, _ *grpc.StreamServerInfo, next grpc.StreamHandler) error {
				activity.Mark()
				defer activity.Mark()
				return next(service, stream)
			}),
		)
	}
	server, err := bridgerpc.NewServer(bridgerpc.Config{APIKey: config.APIKey, TLS: tlsConfig}, options...)
	if err != nil {
		return nil, fmt.Errorf("build gRPC server: %w", err)
	}
	healthpb.RegisterHealthServer(server, readiness)
	return server, nil
}
