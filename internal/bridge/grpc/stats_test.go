package grpc

import (
	"context"
	"testing"
	"time"

	"github.com/PapilioVPN/node/internal/access"
	v1 "github.com/PapilioVPN/node/internal/host/bridge/grpc/proto/v1"
	"github.com/PapilioVPN/node/internal/testutil"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

func TestSystemStatsRequiresMTLS(t *testing.T) {
	listener := localListener(t)
	ctx, stop := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- serve(ctx, listener, time.Second, nil, access.Policy{}) }()
	t.Cleanup(func() {
		stop()
		if err := <-done; err != nil {
			t.Error(err)
		}
	})
	conn, err := grpc.NewClient("passthrough:///"+listener.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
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
	id, err := access.ParseIdentity(testutil.CoreID)
	if err != nil {
		t.Fatal(err)
	}
	policy, err := access.New([]access.Grant{{ID: id, Allow: []access.Operation{access.HostStats}}})
	if err != nil {
		t.Fatal(err)
	}
	address, _ := startTLS(t, pki, policy)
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
