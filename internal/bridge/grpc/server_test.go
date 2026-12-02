package grpc

import (
	"context"
	"errors"
	"net"
	"syscall"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"
)

func TestServeHealth(t *testing.T) {
	listener := localListener(t)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	var serveErr error
	go func() {
		defer close(done)
		serveErr = serve(ctx, listener)
	}()
	awaitStop := func() {
		cancel()
		select {
		case <-done:
			if serveErr != nil {
				t.Errorf("gRPC server stopped with error: %v", serveErr)
			}
		case <-time.After(3 * time.Second):
			t.Error("gRPC server did not stop")
		}
	}
	defer awaitStop()

	conn, err := grpc.NewClient("passthrough:///"+listener.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	client := healthpb.NewHealthClient(conn)
	rpc, cancelRPC := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancelRPC()
	response, err := client.Check(rpc, &healthpb.HealthCheckRequest{})
	if err != nil || response.GetStatus() != healthpb.HealthCheckResponse_SERVING {
		t.Fatalf("Check = %v, %v, want SERVING", response, err)
	}
	if _, err := client.Check(rpc, &healthpb.HealthCheckRequest{Service: "unknown"}); status.Code(err) != codes.NotFound {
		t.Errorf("Check unknown service error = %v, want NotFound", err)
	}
	watch, err := client.Watch(rpc, &healthpb.HealthCheckRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if response, err := watch.Recv(); err != nil || response.GetStatus() != healthpb.HealthCheckResponse_SERVING {
		t.Fatalf("Watch = %v, %v, want SERVING", response, err)
	}
	awaitStop()
	if _, err := watch.Recv(); status.Code(err) != codes.Unavailable {
		t.Errorf("Watch after stop error = %v, want Unavailable", err)
	}
	if conn, err := net.DialTimeout("tcp", listener.Addr().String(), time.Second); err == nil {
		conn.Close()
		t.Error("listener still accepts connections after stop")
	}
}

func TestServeReportsBindFailure(t *testing.T) {
	listener := localListener(t)
	addr := listener.Addr().(*net.TCPAddr).AddrPort()
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	if err := Serve(ctx, addr); !errors.Is(err, syscall.EADDRINUSE) {
		t.Errorf("Serve error = %v, want address in use", err)
	}
}

func localListener(t *testing.T) *net.TCPListener {
	t.Helper()
	listener, err := net.ListenTCP("tcp", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	return listener
}
