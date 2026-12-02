// Package bootstrap connects the configured Node transports.
package bootstrap

import (
	"context"
	"errors"

	grpcbridge "github.com/PapilioVPN/node/internal/bridge/grpc"
	httpbridge "github.com/PapilioVPN/node/internal/bridge/http"
	"github.com/PapilioVPN/node/internal/settings"
	"golang.org/x/sync/errgroup"
)

// Run serves the configured transports and stops the group on failure or cancellation.
func Run(ctx context.Context, cfg settings.Config) error {
	http, grpc := cfg.HTTP.Listen, cfg.GRPC.Listen
	if !http.IsValid() && !grpc.IsValid() {
		return errors.New("http.listen or grpc.listen is required for serve")
	}
	group, serveCtx := errgroup.WithContext(ctx)
	if http.IsValid() {
		group.Go(func() error { return httpbridge.Serve(serveCtx, http) })
	}
	if grpc.IsValid() {
		group.Go(func() error { return grpcbridge.Serve(serveCtx, grpc) })
	}
	err := group.Wait()
	if ctx.Err() != nil && errors.Is(err, ctx.Err()) {
		return nil
	}
	return err
}
