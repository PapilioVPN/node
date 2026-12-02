// Package host composes the host observation capability.
package host

import (
	"context"

	"github.com/PapilioVPN/node/internal/host/bridge"
	hostgrpc "github.com/PapilioVPN/node/internal/host/bridge/grpc"
	hosthttp "github.com/PapilioVPN/node/internal/host/bridge/http"
	"github.com/PapilioVPN/node/internal/host/services"
	"github.com/gofiber/fiber/v3"
	"google.golang.org/grpc"
)

// New wires one sampler and engine connection shared by both transports.
func New(backend services.Backend) *services.Stats {
	return services.NewStats(bridge.Stats{}, backend)
}

func RegisterGRPC(reg grpc.ServiceRegistrar, stats *services.Stats, permit func(context.Context) bool) {
	hostgrpc.Register(reg, stats.Get, permit)
}

func RegisterHTTP(app *fiber.App, ctx context.Context, stats *services.Stats, permit func(fiber.Ctx) bool) {
	hosthttp.Register(app, ctx, stats.Get, permit)
}
