// Package instances connects the Xray instance lifecycle to Node.
package instances

import (
	"github.com/PapilioVPN/node/internal/engines/xray/instances/bridge/grpc"
	"github.com/PapilioVPN/node/internal/engines/xray/instances/bridge/http"
	"github.com/PapilioVPN/node/internal/engines/xray/instances/domain"
	lifecycle "github.com/PapilioVPN/node/internal/engines/xray/instances/services"
	live "github.com/PapilioVPN/node/internal/engines/xray/logs/services"
	"github.com/PapilioVPN/node/internal/settings"
	"github.com/PapilioVPN/node/internal/shared/utils"
	"github.com/go-chi/chi/v5"
	"go.uber.org/fx"
	grpcserver "google.golang.org/grpc"
)

var Module = fx.Module("xray-instances",
	fx.Provide(fx.Annotate(newService, fx.ParamTags("", "", `optional:"true"`))),
	fx.Invoke(register),
)

func newService(config settings.Xray, logs *live.Service, activity *utils.LastSeen) *lifecycle.Service {
	return lifecycle.New(domain.Config{
		ID: config.ID, Executable: config.Executable,
		ConfigFile: config.ConfigFile, RuntimeDirectory: config.RuntimeDirectory,
	}, logs).WithManagementActivity(activity)
}

func register(life fx.Lifecycle, config settings.Xray, service *lifecycle.Service, router *chi.Mux, server *grpcserver.Server) {
	if !config.Enabled() {
		return
	}
	life.Append(fx.Hook{OnStop: service.Close})
	http.Register(router, service)
	grpc.Register(server, service)
}
