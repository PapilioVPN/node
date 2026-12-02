// Package host composes the host observation capability.
package host

import (
	"context"

	hostgrpc "github.com/PapilioVPN/node/internal/host/bridge/grpc"
	"github.com/PapilioVPN/node/internal/host/bridge/native"
	"github.com/PapilioVPN/node/internal/host/services"
	"google.golang.org/grpc"
)

// Register connects host stats to the backend selector and registers its RPC.
// The runtime owner runs the returned sampler with its context.
func Register(reg grpc.ServiceRegistrar, permit func(context.Context) bool, backend func() services.Backend) *services.Stats {
	stats := services.NewStats(native.Stats{}, backend)
	hostgrpc.Register(reg, stats.Get, permit)
	return stats
}
