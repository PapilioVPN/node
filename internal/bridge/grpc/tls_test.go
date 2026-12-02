package grpc

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"testing"
	"time"

	"github.com/PapilioVPN/node/internal/access"
	"github.com/PapilioVPN/node/internal/shared/infra"
	"github.com/PapilioVPN/node/internal/testutil"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func TestMutualTLS(t *testing.T) {
	pki := testutil.NewPKI(t)
	address, _ := startTLS(t, pki, access.Policy{})

	wrongRoot := pki.ClientConfig(&pki.Trusted)
	wrongRoot.RootCAs = x509.NewCertPool()
	for _, tt := range []struct {
		name   string
		config *tls.Config
		ok     bool
	}{
		{"trusted", pki.ClientConfig(&pki.Trusted), true},
		{"missing_client_cert", pki.ClientConfig(nil), false},
		{"untrusted_client", pki.ClientConfig(&pki.Untrusted), false},
		{"untrusted_node", wrongRoot, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			conn, err := grpc.NewClient("passthrough:///"+address, grpc.WithTransportCredentials(credentials.NewTLS(tt.config)))
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()
			check, stop := context.WithTimeout(t.Context(), 2*time.Second)
			defer stop()
			response, err := healthpb.NewHealthClient(conn).Check(check, &healthpb.HealthCheckRequest{})
			if !tt.ok {
				if status.Code(err) != codes.Unavailable {
					t.Errorf("Check error = %v, want a TLS transport rejection", err)
				}
				return
			}
			if status.Code(err) != codes.PermissionDenied {
				t.Fatalf("Check = %v, %v, want denial without a grant", response, err)
			}
		})
	}
}

func TestHealthGrants(t *testing.T) {
	pki := testutil.NewPKI(t)
	core, err := access.ParseIdentity(testutil.CoreID)
	if err != nil {
		t.Fatal(err)
	}
	observer, err := access.ParseIdentity(testutil.ObserverID)
	if err != nil {
		t.Fatal(err)
	}
	policy, err := access.New([]access.Grant{
		{ID: core, Allow: []access.Operation{access.HealthCheck}},
		{ID: observer, Allow: []access.Operation{access.HealthList, access.HealthWatch}},
	})
	if err != nil {
		t.Fatal(err)
	}
	address, drain := startTLS(t, pki, policy)
	for _, tt := range []struct {
		name               string
		cert               *tls.Certificate
		check, list, watch codes.Code
	}{
		{"common name only", &pki.NoID, codes.PermissionDenied, codes.PermissionDenied, codes.PermissionDenied},
		{"multiple identities", &pki.Ambiguous, codes.PermissionDenied, codes.PermissionDenied, codes.PermissionDenied},
		{"core", &pki.Trusted, codes.OK, codes.PermissionDenied, codes.PermissionDenied},
		{"observer", &pki.Observer, codes.PermissionDenied, codes.OK, codes.OK},
	} {
		t.Run(tt.name, func(t *testing.T) {
			conn, err := grpc.NewClient("passthrough:///"+address,
				grpc.WithTransportCredentials(credentials.NewTLS(pki.ClientConfig(tt.cert))))
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()
			ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
			defer cancel()
			ctx = metadata.AppendToOutgoingContext(ctx, "x-controller-id", testutil.CoreID)
			client := healthpb.NewHealthClient(conn)
			response, err := client.Check(ctx, &healthpb.HealthCheckRequest{})
			if status.Code(err) != tt.check || (err == nil && response.GetStatus() != healthpb.HealthCheckResponse_SERVING) {
				t.Errorf("Check = %v, %v, want %v", response, err, tt.check)
			}
			list, err := client.List(ctx, &healthpb.HealthListRequest{})
			if status.Code(err) != tt.list || (err == nil && list.GetStatuses()[""].GetStatus() != healthpb.HealthCheckResponse_SERVING) {
				t.Errorf("List = %v, %v, want %v", list, err, tt.list)
			}
			watch, err := client.Watch(ctx, &healthpb.HealthCheckRequest{})
			if err != nil {
				t.Fatal(err)
			}
			response, err = watch.Recv()
			if status.Code(err) != tt.watch || (err == nil && response.GetStatus() != healthpb.HealthCheckResponse_SERVING) {
				t.Fatalf("Watch = %v, %v, want %v", response, err, tt.watch)
			}
			if tt.watch == codes.OK {
				drain()
				response, err := watch.Recv()
				if err != nil || response.GetStatus() != healthpb.HealthCheckResponse_NOT_SERVING {
					t.Fatalf("Watch during drain = %v, %v, want NOT_SERVING", response, err)
				}
			}
		})
	}
}

func startTLS(t *testing.T, pki testutil.PKI, policy access.Policy) (string, context.CancelFunc) {
	t.Helper()
	security, err := infra.LoadTLS(&pki.Files)
	if err != nil {
		t.Fatal(err)
	}
	listener := localListener(t)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- serve(ctx, listener, time.Second, security, policy) }()
	t.Cleanup(func() {
		cancel()
		select {
		case err := <-done:
			if err != nil {
				t.Error(err)
			}
		case <-time.After(3 * time.Second):
			t.Error("gRPC server did not stop")
		}
	})
	return listener.Addr().String(), cancel
}
