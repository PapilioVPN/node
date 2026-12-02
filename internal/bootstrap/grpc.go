package bootstrap

import (
	"context"
	"crypto/tls"

	hysteriagrpc "github.com/PapilioVPN/node/internal/engines/hysteria/logs/bridge/grpc"
	wggrpc "github.com/PapilioVPN/node/internal/engines/wireguard/diagnostics/bridge/grpc"
	xraygrpc "github.com/PapilioVPN/node/internal/engines/xray/logs/bridge/grpc"
	"github.com/PapilioVPN/node/internal/management/bridge"
	"github.com/PapilioVPN/node/internal/settings"
	"github.com/PapilioVPN/node/internal/shared/utils"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/tap"
)

func newGRPCServer(config settings.Management, tlsConfig *tls.Config, readiness *health.Server, activity *utils.LastSeen) (*grpc.Server, error) {
	return bridge.NewGRPCServer(config, tlsConfig, readiness, activity, logTransportContext)
}

func logTransportContext(ctx context.Context, info *tap.Info) (context.Context, error) {
	ctx, err := xraygrpc.TransportContext(ctx, info)
	if err != nil {
		return nil, err
	}
	ctx, err = wggrpc.TransportContext(ctx, info)
	if err != nil {
		return nil, err
	}
	return hysteriagrpc.TransportContext(ctx, info)
}
