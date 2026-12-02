package bootstrap

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/PapilioVPN/node/internal/engines/hysteria"
	wgevents "github.com/PapilioVPN/node/internal/engines/wireguard/diagnostics/events"
	live "github.com/PapilioVPN/node/internal/engines/xray/logs/services"
	"github.com/PapilioVPN/node/internal/management/bridge"
	"github.com/PapilioVPN/node/internal/settings"
	"go.uber.org/fx"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
)

func registerListeners(
	lifecycle fx.Lifecycle,
	shutdown fx.Shutdowner,
	config settings.Management,
	logger *slog.Logger,
	readiness *health.Server,
	httpServer *http.Server,
	grpcServer *grpc.Server,
	xrayLogs *live.Service,
	wireguardLogs *wgevents.Service,
	hysteriaEngine *hysteria.Engine,
) {
	listeners := bridge.NewListeners(httpServer, grpcServer, config.GRPCAddress, readiness, logger, func() {
		if err := shutdown.Shutdown(fx.ExitCode(1)); err != nil {
			logger.Error("request shutdown", "error", err)
		}
	})
	lifecycle.Append(fx.Hook{
		OnStart: listeners.Start,
		OnStop: func(ctx context.Context) error {
			return listeners.Stop(ctx, func(ctx context.Context) {
				xrayLogs.Close()
				_ = wireguardLogs.Close(ctx)
				hysteriaEngine.CloseLogs()
			})
		},
	})
}
