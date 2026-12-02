package bridge

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"sync"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

// Listeners owns the lifetimes of the two management sockets.
type Listeners struct {
	http        *http.Server
	grpc        *grpc.Server
	grpcAddress string
	readiness   *health.Server
	logger      *slog.Logger
	failed      func()
	serving     sync.WaitGroup
}

func NewListeners(httpServer *http.Server, grpcServer *grpc.Server, grpcAddress string, readiness *health.Server, logger *slog.Logger, failed func()) *Listeners {
	return &Listeners{http: httpServer, grpc: grpcServer, grpcAddress: grpcAddress, readiness: readiness, logger: logger, failed: failed}
}

func (l *Listeners) Start(ctx context.Context) error {
	var listen net.ListenConfig
	httpListener, err := listen.Listen(ctx, "tcp", l.http.Addr)
	if err != nil {
		return fmt.Errorf("listen for HTTP: %w", err)
	}
	grpcListener, err := listen.Listen(ctx, "tcp", l.grpcAddress)
	if err != nil {
		return errors.Join(fmt.Errorf("listen for gRPC: %w", err), httpListener.Close())
	}
	if err := ctx.Err(); err != nil {
		return errors.Join(err, httpListener.Close(), grpcListener.Close())
	}
	l.readiness.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
	l.serving.Go(func() {
		if err := serveHTTP(l.http, httpListener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			l.serveFailed("HTTP", err)
		}
	})
	l.serving.Go(func() {
		if err := l.grpc.Serve(grpcListener); err != nil && !errors.Is(err, grpc.ErrServerStopped) {
			l.serveFailed("gRPC", err)
		}
	})
	l.logger.Info("management listeners ready", "http", httpListener.Addr(), "grpc", grpcListener.Addr())
	return nil
}

func (l *Listeners) serveFailed(protocol string, err error) {
	l.readiness.Shutdown()
	l.logger.Error("management listener failed", "protocol", protocol, "error", err)
	l.failed()
}

func (l *Listeners) Stop(ctx context.Context, closeStreams func(context.Context)) error {
	l.readiness.Shutdown()
	closeStreams(ctx)
	grpcDone := make(chan struct{})
	go func() {
		defer close(grpcDone)
		l.grpc.GracefulStop()
	}()
	httpErr := l.http.Shutdown(ctx)
	if httpErr != nil {
		httpErr = errors.Join(httpErr, l.http.Close())
	}
	var grpcErr error
	select {
	case <-grpcDone:
	case <-ctx.Done():
		grpcErr = ctx.Err()
		l.grpc.Stop()
		<-grpcDone
	}
	l.serving.Wait()
	return errors.Join(httpErr, grpcErr)
}
