package grpc

import (
	"context"
	"crypto/tls"
	"net"
	"testing"
	"time"

	v1 "github.com/PapilioVPN/node/internal/host/bridge/grpc/proto/v1"
	"github.com/PapilioVPN/node/internal/host/services"
	"github.com/PapilioVPN/node/internal/server"
	grpcbridge "github.com/PapilioVPN/node/internal/server/grpc"
	"github.com/PapilioVPN/node/internal/testutil"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

func TestSystemStatsRequiresMTLS(t *testing.T) {
	address := startStats(t, nil, server.Policy{})
	conn, err := grpc.NewClient("passthrough:///"+address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	call, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	err = conn.Invoke(call, "/service.NodeService/GetSystemStats", &emptypb.Empty{}, &emptypb.Empty{})
	if status.Code(err) != codes.PermissionDenied {
		t.Fatalf("GetSystemStats without mTLS = %v, want PermissionDenied", err)
	}
}

func TestSystemStatsUsesGrantBeforeBackendState(t *testing.T) {
	pki := testutil.NewPKI(t)
	id, err := server.ParseIdentity(testutil.CoreID)
	if err != nil {
		t.Fatal(err)
	}
	policy, err := server.New([]server.Grant{{ID: id, Allow: []server.Operation{server.HostStats}}})
	if err != nil {
		t.Fatal(err)
	}
	security, err := server.LoadTLS(&pki.Files)
	if err != nil {
		t.Fatal(err)
	}
	address := startStats(t, security, policy)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	limited, err := grpc.NewClient("passthrough:///"+address,
		grpc.WithTransportCredentials(credentials.NewTLS(pki.ClientConfig(&pki.Observer))))
	if err != nil {
		t.Fatal(err)
	}
	defer limited.Close()
	if _, err := v1.NewNodeServiceClient(limited).GetSystemStats(ctx, &v1.Empty{}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("GetSystemStats without a grant = %v, want PermissionDenied", err)
	}
	conn, err := grpc.NewClient("passthrough:///"+address,
		grpc.WithTransportCredentials(credentials.NewTLS(pki.ClientConfig(&pki.Trusted))))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	got, err := v1.NewNodeServiceClient(conn).GetSystemStats(ctx, &v1.Empty{})
	if status.Code(err) != codes.Unavailable || status.Convert(err).Message() != "backend not initialized" {
		t.Fatalf("GetSystemStats without a backend = %v, %v, want the backend error", got, err)
	}
}

func startStats(t *testing.T, security *tls.Config, policy server.Policy) string {
	t.Helper()
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	var opts []grpc.ServerOption
	if security != nil {
		opts = append(opts, grpc.Creds(credentials.NewTLS(security)))
	}
	rpc := grpc.NewServer(opts...)
	stats := services.NewStats(nil, nil)
	v1.RegisterNodeServiceServer(rpc, New(stats.Get, func(ctx context.Context) bool {
		return grpcbridge.AllowsGRPC(ctx, policy, server.HostStats)
	}))
	done := make(chan error, 1)
	go func() { done <- rpc.Serve(listener) }()
	t.Cleanup(func() {
		rpc.Stop()
		_ = listener.Close()
		if err := <-done; err != nil && err != grpc.ErrServerStopped {
			t.Error(err)
		}
	})
	return listener.Addr().String()
}
