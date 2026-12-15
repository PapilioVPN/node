package main

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/PapilioVPN/node/v2/internal/engines"
	"github.com/PapilioVPN/node/v2/internal/grpcapi/nodev1"
	"github.com/PapilioVPN/node/v2/internal/host"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/emptypb"
)

func TestHostDaemonSamplesAndRemovesItsSocket(t *testing.T) {
	work, err := os.MkdirTemp("", "host-node-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(work) })
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	socket := filepath.Join(work, "host.sock")
	grpcSocket := filepath.Join(work, "host-grpc.sock")
	done := make(chan error, 1)
	manager, err := engines.New(work)
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()
	go func() { done <- serve(ctx, socket, grpcSocket, manager, work, nil) }()
	joined := false
	defer func() {
		cancel()
		if !joined {
			if err := <-done; err != nil {
				t.Error(err)
			}
		}
	}()
	client := &http.Client{Transport: &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, "unix", socket)
		},
	}, Timeout: time.Second}
	defer client.CloseIdleConnections()
	tick := time.NewTicker(10 * time.Millisecond)
	defer tick.Stop()
	var sample host.Stats
	warmup := false
	for !sample.Ready {
		resp, err := client.Get("http://node/v1/host/stats")
		if err == nil {
			err = json.NewDecoder(resp.Body).Decode(&sample)
			_ = resp.Body.Close()
			if err != nil || resp.StatusCode != 200 {
				t.Fatalf("host response: %d, %v", resp.StatusCode, err)
			}
			warmup = warmup || !sample.Ready
		}
		select {
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case <-tick.C:
		}
	}
	if !warmup || sample.CPUCores == 0 || sample.MemTotal == 0 || sample.MemUsed > sample.MemTotal ||
		sample.CPUUsage < 0 || sample.CPUUsage > 100 || sample.SampledAt.IsZero() {
		t.Fatalf("system sample: %+v, warmup %v", sample, warmup)
	}
	var health host.Health
	getJSON(t, client, "http://node/v1/host/health", &health)
	if !health.Ready || health.Version != version || health.SampledAt.IsZero() {
		t.Fatalf("host readiness: %+v", health)
	}
	var info host.Info
	getJSON(t, client, "http://node/v1/host/info", &info)
	if info.NodeVersion != version || info.OS != "linux" || info.Architecture == "" ||
		info.Hostname == "" || info.Memory == nil || info.Memory.Total == 0 || info.RootDisk == nil {
		t.Fatalf("host inventory: %+v", info)
	}
	var statuses []host.Engine
	getJSON(t, client, "http://node/v1/host/engines", &statuses)
	if len(statuses) != 3 || statuses[0].Name != "xray" || statuses[1].Name != "wireguard" || statuses[2].Name != "openvpn" {
		t.Fatalf("engine inventory: %+v", statuses)
	}
	for _, status := range statuses {
		if status.Reachable || status.Started != nil || status.InstalledVersion != "" {
			t.Fatalf("uninstalled engine: %+v", status)
		}
	}
	conn, err := grpc.NewClient("unix://"+grpcSocket, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	rpc := nodev1.NewHostClient(conn)
	h, err := rpc.Health(ctx, &emptypb.Empty{})
	if err != nil || !h.GetReady() || h.GetNodeVersion() != version {
		t.Fatalf("gRPC health: %v, %v", h, err)
	}
	stats, err := rpc.Stats(ctx, &emptypb.Empty{})
	if err != nil || !stats.GetSampleAvailable() || stats.GetSampledAt() == nil || stats.GetMemTotal() == 0 {
		t.Fatalf("gRPC stats: %v, %v", stats, err)
	}
	gotInfo, err := rpc.Info(ctx, &emptypb.Empty{})
	if err != nil || gotInfo.GetNodeVersion() != version || gotInfo.GetHostname() != info.Hostname ||
		gotInfo.GetMemory().GetTotalBytes() != info.Memory.Total {
		t.Fatalf("gRPC info: %v, %v", gotInfo, err)
	}
	gotEngines, err := rpc.Engines(ctx, &emptypb.Empty{})
	if err != nil || !proto.Equal(gotEngines, nodev1.EncodeEngines(statuses)) {
		t.Fatalf("gRPC engines: %v, %v", gotEngines, err)
	}
	digest := strings.Repeat("0", 64)
	_, err = nodev1.NewGeoIPClient(conn).Block(ctx, &nodev1.GeoIPBlockRequest{
		Interfaces: []string{"wg0"}, Sha256: digest, Group: "ir",
	})
	if status.Code(err) != codes.NotFound {
		t.Fatalf("gRPC missing GeoIP artifact: %v", err)
	}
	for _, tt := range []struct {
		body string
		want int
	}{
		{`{"interfaces":["wg0"],"group":"ir","sha256":"` + digest + `"}`, http.StatusNotFound},
		{`{"interfaces":["wg0"],"group":"ir","file":"/etc/passwd"}`, http.StatusBadRequest},
	} {
		req, err := http.NewRequestWithContext(ctx, http.MethodPut, "http://node/v1/host/geoip", strings.NewReader(tt.body))
		if err != nil {
			t.Fatal(err)
		}
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != tt.want {
			t.Fatalf("HTTP GeoIP status = %d, want %d", resp.StatusCode, tt.want)
		}
	}
	idle, err := (&net.Dialer{}).DialContext(ctx, "unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	defer idle.Close()
	cancel()
	err = <-done
	joined = true
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{socket, grpcSocket} {
		if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("daemon socket %s survived shutdown: %v", path, err)
		}
	}
}

func getJSON(t *testing.T, client *http.Client, url string, dest any) {
	t.Helper()
	response, err := client.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("%s: status %d", url, response.StatusCode)
	}
	if err := json.NewDecoder(response.Body).Decode(dest); err != nil {
		t.Fatal(err)
	}
}
