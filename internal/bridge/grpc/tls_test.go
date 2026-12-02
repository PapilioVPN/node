package grpc

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"testing"
	"time"

	"github.com/PapilioVPN/node/internal/shared/infra"
	"github.com/PapilioVPN/node/internal/testutil"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"
)

func TestMutualTLS(t *testing.T) {
	pki := testutil.NewPKI(t)
	security, err := infra.LoadTLS(&pki.Files)
	if err != nil {
		t.Fatal(err)
	}
	listener := localListener(t)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- serve(ctx, listener, time.Second, security) }()
	defer func() {
		cancel()
		select {
		case err := <-done:
			if err != nil {
				t.Error(err)
			}
		case <-time.After(3 * time.Second):
			t.Error("gRPC server did not stop")
		}
	}()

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
			conn, err := grpc.NewClient("passthrough:///"+listener.Addr().String(), grpc.WithTransportCredentials(credentials.NewTLS(tt.config)))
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
			if err != nil || response.GetStatus() != healthpb.HealthCheckResponse_SERVING {
				t.Fatalf("Check = %v, %v, want SERVING", response, err)
			}
		})
	}
}
