// Package grpc owns the Node gRPC listener and its transport health probe.
package grpc

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"time"

	bridge "github.com/PapilioVPN/go-bridge/api/grpc/server"
	"github.com/PapilioVPN/node/internal/server"
	"golang.org/x/net/netutil"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/peer"
)

// Serve runs gRPC on the validated address until the context is canceled.
func Serve(ctx context.Context, address netip.AddrPort, timeout time.Duration, security *tls.Config, policy server.Policy, register func(grpc.ServiceRegistrar)) error {
	if ctx.Err() != nil {
		return nil
	}
	listener, err := net.ListenTCP("tcp", net.TCPAddrFromAddrPort(address))
	if err != nil {
		return fmt.Errorf("listen gRPC: %w", err)
	}
	return serve(ctx, listener, timeout, security, policy, register)
}

func serve(ctx context.Context, listener net.Listener, timeout time.Duration, security *tls.Config, policy server.Policy, register func(grpc.ServiceRegistrar)) error {
	defer listener.Close()
	rpc, err := bridge.NewServer(bridge.Config{TLS: security},
		grpc.ConnectionTimeout(5*time.Second),
		grpc.MaxRecvMsgSize(1024),
		grpc.MaxConcurrentStreams(32),
		grpc.WaitForHandlers(true),
	)
	if err != nil {
		return fmt.Errorf("create gRPC server: %w", err)
	}
	probe := health.NewServer()
	if security == nil {
		healthpb.RegisterHealthServer(rpc, probe)
	} else {
		healthpb.RegisterHealthServer(rpc, healthGate{probe: probe, policy: policy})
	}
	if register != nil {
		register(rpc)
	}

	stopped := make(chan error, 1)
	stop := context.AfterFunc(ctx, func() {
		probe.Shutdown()
		stopped <- drain(rpc, timeout)
	})
	err = rpc.Serve(netutil.LimitListener(listener, 128))
	var drainErr error
	if stop() {
		rpc.Stop()
	} else {
		drainErr = <-stopped
	}
	if err != nil && !(errors.Is(err, grpc.ErrServerStopped) && ctx.Err() != nil) {
		return errors.Join(fmt.Errorf("serve gRPC: %w", err), drainErr)
	}
	return drainErr
}

func drain(server *grpc.Server, timeout time.Duration) error {
	forced := make(chan struct{})
	timer := time.AfterFunc(timeout, func() {
		defer close(forced)
		server.Stop()
	})
	server.GracefulStop()
	if timer.Stop() {
		return nil
	}
	<-forced
	return fmt.Errorf("drain gRPC: %w", context.DeadlineExceeded)
}

// AllowsGRPC checks the grant using only the verified TLS peer.
func AllowsGRPC(ctx context.Context, policy server.Policy, op server.Operation) bool {
	client, ok := peer.FromContext(ctx)
	if !ok {
		return false
	}
	info, ok := client.AuthInfo.(credentials.TLSInfo)
	return ok && policy.Allows(info.State.VerifiedChains, op)
}
