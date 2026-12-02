package host

import (
	"context"
	"net"
	"testing"
	"time"

	v1 "github.com/PapilioVPN/node/internal/host/bridge/grpc/proto/v1"
	"github.com/PapilioVPN/node/internal/host/services"
	"github.com/PapilioVPN/node/internal/server"
	nodebridge "github.com/PapilioVPN/node/internal/server"
	grpcbridge "github.com/PapilioVPN/node/internal/server/grpc"
	"github.com/PapilioVPN/node/internal/testutil"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

func TestSystemStatsWithBackend(t *testing.T) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	pki := testutil.NewPKI(t)
	security, err := nodebridge.LoadTLS(&pki.Files)
	if err != nil {
		t.Fatal(err)
	}
	id, err := server.ParseIdentity(testutil.CoreID)
	if err != nil {
		t.Fatal(err)
	}
	policy, err := server.New([]server.Grant{{ID: id, Allow: []server.Operation{server.HostStats}}})
	if err != nil {
		t.Fatal(err)
	}
	rpc := grpc.NewServer(grpc.Creds(credentials.NewTLS(security)))
	sampler := Register(rpc, func(ctx context.Context) bool {
		return grpcbridge.AllowsGRPC(ctx, policy, server.HostStats)
	},
		func() services.Backend { return runningBackend(42) })
	ctx, cancel := context.WithCancel(t.Context())
	sampled, served := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(sampled)
		sampler.Run(ctx)
	}()
	go func() {
		defer close(served)
		_ = rpc.Serve(listener)
	}()
	t.Cleanup(func() {
		cancel()
		rpc.Stop()
		<-served
		<-sampled
	})
	conn, err := grpc.NewClient("passthrough:///"+listener.Addr().String(),
		grpc.WithTransportCredentials(credentials.NewTLS(pki.ClientConfig(&pki.Trusted))))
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
