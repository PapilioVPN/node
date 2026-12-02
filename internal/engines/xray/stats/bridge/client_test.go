package bridge

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/PapilioVPN/node/internal/engines/xray/stats/domain"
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
	client, err := Open(socket)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	if client.started() {
		t.Fatal("no engine is listening")
	}

	var calls atomic.Int32
	start := func() func() {
		t.Helper()
		server := grpc.NewServer(grpc.UnknownServiceHandler(func(_ any, stream grpc.ServerStream) error {
			if method, _ := grpc.MethodFromServerStream(stream); method != sysStats {
				return status.Error(codes.Unimplemented, "unexpected method")
			}
			if err := stream.RecvMsg(&emptypb.Empty{}); err != nil {
				return err
			}
			calls.Add(1)
			return stream.SendMsg(&SysStatsResponse{
				NumGoroutine: 8, NumGc: 12, Alloc: 1 << 40, TotalAlloc: 1 << 50,
				Sys: 1 << 42, Mallocs: 100, Frees: 22, LiveObjects: 78,
				PauseTotalNs: 12345, Uptime: 42,
			})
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
		for !client.started() {
			select {
			case <-ctx.Done():
				t.Fatal("client did not reconnect")
			case <-time.After(10 * time.Millisecond):
			}
		}
	}
	wait()
	sample, err := client.Read(ctx)
	want := domain.Stats{
		NumGoroutine: 8, NumGC: 12, Alloc: 1 << 40, TotalAlloc: 1 << 50,
		Sys: 1 << 42, Mallocs: 100, Frees: 22, LiveObjects: 78,
		PauseTotalNs: 12345, Uptime: 42,
	}
	if err != nil || sample != want || calls.Load() != 1 {
		t.Fatalf("Read = %+v, %v, %d calls, want %+v with one call", sample, err, calls.Load(), want)
	}
	got, ready, err := client.Uptime(ctx)
	if err != nil || !ready || got != 42 || calls.Load() != 2 {
		t.Fatalf("Uptime = %d, %v, want 42", got, err)
	}

	stop()
	got, ready, err = client.Uptime(ctx)
	if got != 0 || ready || !errors.Is(err, domain.ErrStopped) {
		t.Fatalf("after stop Uptime = %d, %v, want stopped", got, err)
	}
	start()
	wait()
	if got, ready, err := client.Uptime(ctx); err != nil || !ready || got != 42 {
		t.Fatalf("after restart Uptime = %d, %v, want 42", got, err)
	}
}
