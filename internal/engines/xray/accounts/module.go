// Package accounts exposes live Xray inbound account operations to Node management clients.
package accounts

import (
	"context"
	"fmt"

	"github.com/PapilioVPN/node/internal/engines/xray/accounts/bridge/grpc"
	"github.com/PapilioVPN/node/internal/engines/xray/accounts/bridge/http"
	"github.com/PapilioVPN/node/internal/engines/xray/accounts/native"
	membership "github.com/PapilioVPN/node/internal/engines/xray/accounts/services"
	lifecycle "github.com/PapilioVPN/node/internal/engines/xray/instances/services"
	"github.com/PapilioVPN/node/internal/settings"
	"github.com/go-chi/chi/v5"
	"go.uber.org/fx"
	grpcserver "google.golang.org/grpc"
)

var Module = fx.Module("xray-accounts", fx.Invoke(register))

func register(life fx.Lifecycle, config settings.Xray, instances *lifecycle.Service, router *chi.Mux, server *grpcserver.Server) {
	if !config.Enabled() {
		return
	}
	client := native.New(instances)
	if config.StateDirectory != "" {
		life.Append(fx.Hook{
			OnStart: func(context.Context) error {
				if err := client.OpenRecovery(config.StateDirectory, config.ID); err != nil {
					return fmt.Errorf("open Xray account recovery state: %w", err)
				}
				return nil
			},
			OnStop: client.CloseRecovery,
		})
	}
	instances.SetAccountInitializer(client.Initialize)
	service := membership.New(client)
	http.Register(router, service)
	grpc.Register(server, service)
}
