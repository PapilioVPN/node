package host

import (
	"context"
	"net"
	"testing"
	"time"

	v1 "github.com/PapilioVPN/node/internal/host/bridge/grpc/proto/v1"
	"github.com/PapilioVPN/node/internal/host/services"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func TestSystemStatsWithBackend(t *testing.T) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := grpc.NewServer()
	sampler := Register(server, func(context.Context) bool { return true },
		func() services.Backend { return runningBackend(42) })
	ctx, cancel := context.WithCancel(t.Context())
	sampled, served := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(sampled)
		sampler.Run(ctx)
	}()
	go func() {
		defer close(served)
		_ = server.Serve(listener)
	}()
	t.Cleanup(func() {
		cancel()
		server.Stop()
		<-served
		<-sampled
	})
	conn, err := grpc.NewClient("passthrough:///"+listener.Addr().String(),
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	call, stop := context.WithTimeout(ctx, 5*time.Second)
	defer stop()
	client := v1.NewNodeServiceClient(conn)
	poll := time.NewTicker(20 * time.Millisecond)
	defer poll.Stop()
	for {
		got, err := client.GetSystemStats(call, &v1.Empty{})
		if err != nil {
			t.Fatal(err)
		}
		if got.GetUptime() != 42 {
			t.Fatalf("uptime = %d, want the backend's 42 seconds", got.GetUptime())
		}
		if total := got.GetMemTotal(); total > 0 {
			if got.GetMemUsed() > total || got.GetCpuCores() == 0 || got.GetCpuUsage() < 0 || got.GetCpuUsage() > 100 {
				t.Fatalf("invalid host sample: %v", got)
			}
			return
		}
		select {
		case <-poll.C:
		case <-call.Done():
			t.Fatal("no complete host sample")
		}
	}
}

type runningBackend uint64

func (runningBackend) Started() bool { return true }
func (b runningBackend) Uptime(context.Context) (uint64, error) {
	return uint64(b), nil
}
