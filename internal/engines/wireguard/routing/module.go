// Package routing owns the optional Linux forwarding rules for WireGuard.
package routing

import (
	"github.com/PapilioVPN/node/internal/engines/wireguard/routing/services"
	"github.com/PapilioVPN/node/internal/settings"
	"go.uber.org/fx"
)

var Module = fx.Module("wireguard-routing", fx.Provide(newRouting))

func newRouting(config settings.WireGuard, lifecycle fx.Lifecycle) *services.Service {
	service := services.New(config.Routing)
	if config.Routing != nil {
		lifecycle.Append(fx.Hook{OnStart: service.Open, OnStop: service.Close})
	}
	return service
}
