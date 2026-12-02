package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	enginestats "github.com/PapilioVPN/node/internal/engines/xray/stats"
	enginebridge "github.com/PapilioVPN/node/internal/engines/xray/stats/bridge"
	enginegrpc "github.com/PapilioVPN/node/internal/engines/xray/stats/bridge/grpc"
	enginehttp "github.com/PapilioVPN/node/internal/engines/xray/stats/bridge/http"
	"github.com/PapilioVPN/node/internal/host"
	hostgrpc "github.com/PapilioVPN/node/internal/host/bridge/grpc"
	v1 "github.com/PapilioVPN/node/internal/host/bridge/grpc/proto/v1"
	"github.com/PapilioVPN/node/internal/host/services"
	"github.com/PapilioVPN/node/internal/server"
	grpcbridge "github.com/PapilioVPN/node/internal/server/grpc"
	httpbridge "github.com/PapilioVPN/node/internal/server/http"
	"github.com/gofiber/fiber/v3"
	"github.com/spf13/cobra"
	"golang.org/x/sync/errgroup"
	grpcgo "google.golang.org/grpc"
)

func serveCommand() *cobra.Command {
	var path string
	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Serve the configured local Node health endpoints",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := loadConfig(path)
			if err != nil {
				return err
			}
			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			return serveNode(ctx, cfg)
		},
	}
	cmd.Flags().StringVar(&path, "config", defaultPath, "Path to the Node configuration file")
	return cmd
}

// serveNode serves the configured transports and stops the group on failure or cancellation.
func serveNode(ctx context.Context, cfg Config) error {
	http, grpc := cfg.HTTP.Listen, cfg.GRPC.Listen
	if !http.IsValid() && !grpc.IsValid() {
		return errors.New("http.listen or grpc.listen is required for serve")
	}
	if ctx.Err() != nil {
		return nil
	}
	security, err := server.LoadTLS(cfg.TLS)
	if err != nil {
		return err
	}
	hasHost := security != nil && cfg.Access.Has(server.HostStats)
	hasBackend := security != nil && cfg.Access.Has(server.BackendStats)
	hasTraffic := security != nil && (cfg.Access.Has(server.TrafficRead) || cfg.Access.Has(server.TrafficReset))
	var engine *enginebridge.Client
	if cfg.XraySocket != "" && (hasHost || hasBackend || hasTraffic) {
		engine, err = enginebridge.Open(cfg.XraySocket)
		if err != nil {
			return fmt.Errorf("connect Xray stats: %w", err)
		}
		defer engine.Close()
	}
	backend := enginestats.New(engine)
	traffic := enginestats.NewTraffic(engine)
	var uptime services.Backend
	if engine != nil && hasHost {
		uptime = engine
	}
	stats := host.New(uptime)
	group, serveCtx := errgroup.WithContext(ctx)
	if uptime != nil {
		group.Go(func() error {
			stats.Run(serveCtx)
			return nil
		})
	}
	timeout := cfg.Node.ShutdownTimeout
	var httpErr, grpcErr error
	if http.IsValid() {
		group.Go(func() error {
			httpErr = httpbridge.Serve(serveCtx, http, timeout, security, cfg.Access, func(app *fiber.App) {
				host.RegisterHTTP(app, serveCtx, stats, func(c fiber.Ctx) bool {
					return httpbridge.Allows(c, cfg.Access, server.HostStats)
				})
				enginehttp.Register(app, serveCtx, backend.Get, func(c fiber.Ctx) bool {
					return httpbridge.Allows(c, cfg.Access, server.BackendStats)
				})
				enginehttp.Traffic(app, serveCtx, traffic.Get, func(c fiber.Ctx, reset bool) bool {
					return httpbridge.Allows(c, cfg.Access, trafficGrant(reset))
				})
			})
			return httpErr
		})
	}
	if grpc.IsValid() {
		group.Go(func() error {
			grpcErr = grpcbridge.Serve(serveCtx, grpc, timeout, security, cfg.Access, func(reg grpcgo.ServiceRegistrar) {
				v1.RegisterNodeServiceServer(reg, nodeStats{
					Stats: hostgrpc.New(stats.Get, func(ctx context.Context) bool {
						return grpcbridge.AllowsGRPC(ctx, cfg.Access, server.HostStats)
					}),
					backend: enginegrpc.Handler(backend.Get, func(ctx context.Context) bool {
						return grpcbridge.AllowsGRPC(ctx, cfg.Access, server.BackendStats)
					}),
					traffic: enginegrpc.Traffic(traffic.Get, func(ctx context.Context, reset bool) bool {
						return grpcbridge.AllowsGRPC(ctx, cfg.Access, trafficGrant(reset))
					}),
				})
			})
			return grpcErr
		})
	}
	// The group cancels siblings on the first failure. Retain all stop errors.
	_ = group.Wait()
	return errors.Join(httpErr, grpcErr)
}
