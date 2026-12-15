//go:build linux

package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"github.com/PapilioVPN/node/v2/internal/engines"
	"github.com/PapilioVPN/node/v2/internal/grpcapi"
	"github.com/PapilioVPN/node/v2/internal/hoststats"
	"github.com/PapilioVPN/node/v2/internal/httpapi"
	"github.com/PapilioVPN/node/v2/internal/maint"
	"google.golang.org/grpc"
)

func listen(path string) (*net.UnixListener, error) {
	if !filepath.IsAbs(path) {
		return nil, errors.New("socket path must be absolute")
	}
	dir, err := os.Lstat(filepath.Dir(path))
	if err != nil {
		return nil, err
	}
	st, ok := dir.Sys().(*syscall.Stat_t)
	if !ok || !dir.IsDir() || dir.Mode().Perm() != 0700 || st.Uid != uint32(os.Geteuid()) {
		return nil, errors.New("socket parent must be an owned directory with mode 0700")
	}
	return net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
}

func serve(ctx context.Context, path, grpcPath string, manager *engines.Manager, geoIPDir string, store *maint.Store) error {
	if !filepath.IsAbs(geoIPDir) {
		return errors.New("GeoIP directory must be absolute")
	}
	if grpcPath != "" && filepath.Clean(path) == filepath.Clean(grpcPath) {
		return errors.New("HTTP and gRPC must use distinct sockets")
	}
	listener, err := listen(path)
	if err != nil {
		return fmt.Errorf("HTTP listener: %w", err)
	}
	defer listener.Close()

	var sampler hoststats.Sampler
	var grpcServer *grpc.Server
	done := make(chan error, 2)
	servers := 1
	if grpcPath != "" {
		socket, err := listen(grpcPath)
		if err != nil {
			return fmt.Errorf("gRPC listener: %w", err)
		}
		defer socket.Close()
		grpcServer = grpc.NewServer(grpc.MaxRecvMsgSize(4 << 10))
		grpcapi.Register(grpcServer, &sampler, manager, version)
		grpcapi.RegisterGeoIP(grpcServer, geoIPDir)
		grpcapi.RegisterMaint(grpcServer, store)
		go func() { done <- grpcServer.Serve(socket) }()
		servers++
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	sampled := make(chan struct{})
	go func() {
		defer close(sampled)
		sampler.Run(ctx)
	}()
	server := &http.Server{
		Handler: httpapi.Handler(&sampler, manager, version, geoIPDir, store), ReadTimeout: 2 * time.Second,
		WriteTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second,
		BaseContext: func(net.Listener) context.Context { return ctx },
	}
	go func() { done <- server.Serve(listener) }()

	var serveErr error
	select {
	case serveErr = <-done:
		servers--
	case <-ctx.Done():
	}
	cancel()
	drain, end := context.WithTimeout(context.Background(), 3*time.Second)
	defer end()
	var grpcStopped chan struct{}
	if grpcServer != nil {
		grpcStopped = make(chan struct{})
		go func() {
			defer close(grpcStopped)
			grpcServer.GracefulStop()
		}()
	}
	if err := server.Shutdown(drain); err != nil {
		_ = server.Close()
		serveErr = errors.Join(serveErr, fmt.Errorf("drain HTTP listener: %w", err))
	}
	if grpcStopped != nil {
		select {
		case <-grpcStopped:
		case <-drain.Done():
			grpcServer.Stop()
			<-grpcStopped
		}
	}
	for range servers {
		err := <-done
		if err != nil && !errors.Is(err, http.ErrServerClosed) && !errors.Is(err, grpc.ErrServerStopped) {
			serveErr = errors.Join(serveErr, err)
		}
	}
	<-sampled
	return serveErr
}
