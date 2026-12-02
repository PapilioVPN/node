package bridge

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	v1 "github.com/PapilioVPN/node/internal/host/bridge/grpc/proto/v1"
	"github.com/PapilioVPN/node/internal/host/domain"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

func TestXrayUptime(t *testing.T) {
	dir, err := os.MkdirTemp("", "papilio-stats-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	socket := filepath.Join(dir, "xray.sock")
	client, err := OpenXray(socket)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	if client.Started() {
		t.Fatal("no engine is listening")
	}

	start := func() func() {
		t.Helper()
		server := grpc.NewServer(grpc.UnknownServiceHandler(func(_ any, stream grpc.ServerStream) error {
			if method, _ := grpc.MethodFromServerStream(stream); method != sysStats {
				return status.Error(codes.Unimplemented, "unexpected method")
			}
			if err := stream.RecvMsg(&emptypb.Empty{}); err != nil {
				return err
			}
			return stream.SendMsg(&v1.SysStatsResponse{Uptime: 42})
		}))
		l, err := net.Listen("unix", socket)
		if err != nil {
			t.Fatal(err)
		}
		done := make(chan struct{})
		go func() {
			defer close(done)
			_ = server.Serve(l)
		}()
		t.Cleanup(func() {
			server.Stop()
			_ = l.Close()
			<-done
		})
		return server.Stop
	}
	stop := start()

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	wait := func() {
		t.Helper()
		for !client.Started() {
			select {
			case <-ctx.Done():
				t.Fatal("client did not reconnect")
			case <-time.After(10 * time.Millisecond):
			}
		}
	}
	wait()
	got, err := client.Uptime(ctx)
	if err != nil || got != 42 {
		t.Fatalf("Uptime = %d, %v, want 42", got, err)
	}

	stop()
	got, err = client.Uptime(ctx)
	if got != 0 || !errors.Is(err, domain.ErrBackendStopped) {
		t.Fatalf("after stop Uptime = %d, %v, want stopped", got, err)
	}
	start()
	wait()
	if got, err := client.Uptime(ctx); err != nil || got != 42 {
		t.Fatalf("after restart Uptime = %d, %v, want 42", got, err)
	}
}
