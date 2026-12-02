// Package bootstrap connects the configured Node transports.
package bootstrap

import (
	"context"
	"errors"

	grpcbridge "github.com/PapilioVPN/node/internal/bridge/grpc"
	httpbridge "github.com/PapilioVPN/node/internal/bridge/http"
	"github.com/PapilioVPN/node/internal/settings"
	"github.com/PapilioVPN/node/internal/shared/infra"
	"golang.org/x/sync/errgroup"
)

// Run serves the configured transports and stops the group on failure or cancellation.
func Run(ctx context.Context, cfg settings.Config) error {
	http, grpc := cfg.HTTP.Listen, cfg.GRPC.Listen
	if !http.IsValid() && !grpc.IsValid() {
		return errors.New("http.listen or grpc.listen is required for serve")
	}
	if ctx.Err() != nil {
		return nil
	}
	security, err := infra.LoadTLS(cfg.TLS)
	if err != nil {
		return err
	}
	group, serveCtx := errgroup.WithContext(ctx)
	timeout := cfg.Node.ShutdownTimeout
	var httpErr, grpcErr error
	if http.IsValid() {
		group.Go(func() error {
			httpErr = httpbridge.Serve(serveCtx, http, timeout, security, cfg.Access)
			return httpErr
		})
	}
	if grpc.IsValid() {
		group.Go(func() error {
			grpcErr = grpcbridge.Serve(serveCtx, grpc, timeout, security, cfg.Access)
			return grpcErr
		})
	}
	// The group cancels siblings on the first failure. Retain all stop errors.
	_ = group.Wait()
	return errors.Join(httpErr, grpcErr)
}
