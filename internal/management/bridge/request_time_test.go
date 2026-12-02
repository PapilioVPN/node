package bridge

import (
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	bridgerpc "github.com/PapilioVPN/go-bridge/api/grpc/client"
	"github.com/PapilioVPN/node/internal/settings"
	"google.golang.org/grpc/codes"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"
)

func TestRequestTimeRequiresAuthentication(t *testing.T) {
	config := settings.Management{APIKey: "test-key", TLS: settings.TLS{CertFile: "test"}, RenewLeaseOnAuthRequest: true}
	seen := NewRequestTracker(config)
	if seen == nil || NewRequestTracker(settings.Management{APIKey: config.APIKey}) != nil {
		t.Fatal("unexpected tracker configuration")
	}
	readiness := NewReadiness()
	readiness.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)

	httpServer := httptest.NewTLSServer(NewHTTPRouter(config, readiness, seen))
	t.Cleanup(httpServer.Close)
	grpcServer, err := NewGRPCServer(config, httpServer.TLS, readiness, seen, nil)
	if err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- grpcServer.Serve(listener) }()
	t.Cleanup(func() {
		grpcServer.Stop()
		<-done
	})
	httpCall := func(key string, want int) {
		t.Helper()
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, httpServer.URL+"/healthz", nil)
		if err != nil {
			t.Fatal(err)
		}
		if key != "" {
			req.Header.Set("X-API-Key", key)
		}
		res, err := httpServer.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		if res.StatusCode != want {
			t.Fatalf("HTTP status = %d, want %d", res.StatusCode, want)
		}
	}
	grpcCall := func(key string) error {
		t.Helper()
		clientTLS := httpServer.Client().Transport.(*http.Transport).TLSClientConfig.Clone()
		conn, err := bridgerpc.NewClient(bridgerpc.Config{Target: listener.Addr().String(), APIKey: key, TLS: clientTLS})
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()
		_, err = healthpb.NewHealthClient(conn).Check(t.Context(), &healthpb.HealthCheckRequest{})
		return err
	}

	httpCall("", http.StatusUnauthorized)
	if err := grpcCall("wrong-key"); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("unauthenticated gRPC request: %v", err)
	}
	if !seen.Latest().IsZero() {
		t.Fatal("unauthenticated request recorded a timestamp")
	}
	httpCall(config.APIKey, http.StatusNoContent)
	httpTime := seen.Latest()
	if httpTime.IsZero() {
		t.Fatal("HTTP did not record the timestamp")
	}
	if err := grpcCall(config.APIKey); err != nil {
		t.Fatal(err)
	}
	if !seen.Latest().After(httpTime) {
		t.Fatal("gRPC did not advance the timestamp")
	}
}
