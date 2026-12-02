package native

import (
	"context"
	"errors"
	"net"
	"slices"
	"sync/atomic"
	"testing"

	"github.com/PapilioVPN/node/internal/engines/xray/routing/domain"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

func TestProbeForwardsSelectorsAndPublishResultOnce(t *testing.T) {
	listener := bufconn.Listen(64 << 10)
	prefixes := []string{"ip_", "", "OUTBOUND", "ip_"}
	var calls atomic.Int32
	server := grpc.NewServer(grpc.UnknownServiceHandler(func(_ any, stream grpc.ServerStream) error {
		method, _ := grpc.MethodFromServerStream(stream)
		if method != testRouteMethod {
			return status.Error(codes.Unimplemented, method)
		}
		var req TestRouteRequest
		if err := stream.RecvMsg(&req); err != nil {
			return err
		}
		if !req.PublishResult || !slices.Equal(req.FieldSelectors, prefixes) {
			t.Errorf("forwarded flag=%v prefixes=%q", req.PublishResult, req.FieldSelectors)
		}
		switch calls.Add(1) {
		case 1:
			return stream.SendMsg(&RouteContext{User: "native", OutboundTag: "out"})
		case 2:
			return status.Error(codes.Unavailable, "lost acknowledgement")
		default:
			return stream.SendMsg(&RouteContext{OutboundTag: "out", TargetIps: [][]byte{{1, 2, 3}}})
		}
	}))
	done := make(chan struct{})
	go func() { _ = server.Serve(listener); close(done) }()
	t.Cleanup(func() { server.Stop(); <-done })
	conn, err := grpc.NewClient("passthrough:///fixture", grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return listener.DialContext(ctx) }),
		grpc.WithDefaultServiceConfig(`{"methodConfig":[{"name":[{}],"retryPolicy":{"maxAttempts":3,"initialBackoff":"0.001s",
			"maxBackoff":"0.001s","backoffMultiplier":1,"retryableStatusCodes":["UNAVAILABLE"]}}]}`))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	client := New(&activeFixture{conn: conn})
	probe := domain.RouteProbe{User: "request", FieldSelectors: prefixes, PublishResult: true}

	got, err := client.TestRoute(t.Context(), "primary", probe)
	if err != nil || got.User != "native" || got.OutboundTag != "out" {
		t.Fatalf("native response: %+v, %v", got, err)
	}
	got, err = client.TestRoute(t.Context(), "primary", probe)
	if status.Code(err) != codes.Unavailable || got.OutboundTag != "" || calls.Load() != 2 {
		t.Fatalf("lost response: %+v, %v, native calls=%d", got, err, calls.Load())
	}
	got, err = client.TestRoute(t.Context(), "primary", probe)
	if !errors.Is(err, domain.ErrUnavailable) || got.OutboundTag != "" || calls.Load() != 3 {
		t.Fatalf("malformed response: %+v, %v, native calls=%d", got, err, calls.Load())
	}
}
