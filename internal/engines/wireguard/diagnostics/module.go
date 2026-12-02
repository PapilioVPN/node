// Package diagnostics exposes WireGuard logs and runtime observations.
package diagnostics

import (
	"time"

	bridgegrpc "github.com/PapilioVPN/node/internal/engines/wireguard/diagnostics/bridge/grpc"
	bridgehttp "github.com/PapilioVPN/node/internal/engines/wireguard/diagnostics/bridge/http"
	process "github.com/PapilioVPN/node/internal/engines/wireguard/diagnostics/services"
	"github.com/PapilioVPN/node/internal/settings"
	"github.com/go-chi/chi/v5"
	"go.uber.org/fx"
	"google.golang.org/grpc"
)

var Module = fx.Module("wireguard-diagnostics", fx.Provide(newLogs, newProbe, func() *process.Runtime { return new(process.Runtime) }), fx.Invoke(register))

func newProbe(config settings.WireGuard) *process.Probe {
	if config.Probe == nil {
		return process.NewProbe("", "", 0)
	}
	options := config.Probe
	return process.NewProbe(options.URL, options.Interface, time.Duration(options.TimeoutMilliseconds)*time.Millisecond)
}

func newLogs(lifecycle fx.Lifecycle, config settings.WireGuard) *process.Logs {
	service := process.NewLogs(config.Interface)
	lifecycle.Append(fx.Hook{OnStop: service.Close})
	return service
}

func register(config settings.WireGuard, router *chi.Mux, server *grpc.Server, logs *process.Logs, runtime *process.Runtime, check *process.Probe) {
	if config.Enabled() {
		bridgehttp.Register(router, logs, runtime, check)
		bridgegrpc.Register(server, logs, runtime, check)
	}
}
