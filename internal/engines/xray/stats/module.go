// Package stats connects Xray statistics to Node's management APIs.
package stats

import (
	lifecycle "github.com/PapilioVPN/node/internal/engines/xray/instances/services"
	online "github.com/PapilioVPN/node/internal/engines/xray/presence/services"
	"github.com/PapilioVPN/node/internal/engines/xray/stats/bridge/grpc"
	"github.com/PapilioVPN/node/internal/engines/xray/stats/bridge/http"
	"github.com/PapilioVPN/node/internal/engines/xray/stats/native"
	runtime "github.com/PapilioVPN/node/internal/engines/xray/stats/services"
	traffic "github.com/PapilioVPN/node/internal/engines/xray/usage/services"
	"github.com/PapilioVPN/node/internal/settings"
	"github.com/go-chi/chi/v5"
	"go.uber.org/fx"
	grpcserver "google.golang.org/grpc"
)

var Module = fx.Module("xray-stats", fx.Invoke(register))

func register(life fx.Lifecycle, config settings.Xray, instance *lifecycle.Service, router *chi.Mux, server *grpcserver.Server) {
	if !config.Enabled() {
		return
	}
	service := runtime.New(instance)
	life.Append(fx.Hook{OnStop: service.Close})
	http.Register(router, service)
	concurrency := config.ResetScopeConcurrency
	if config.NativeScopeReset {
		concurrency = 1
	}
	trafficService := traffic.New(native.NewTraffic(instance, config.NativeScopeReset), config.ResetEngineStats, concurrency)
	http.RegisterTraffic(router, trafficService)
	onlineService := online.New(native.NewOnline(instance))
	http.RegisterOnline(router, onlineService)
	grpc.Register(server, service, trafficService, onlineService)
}
