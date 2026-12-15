package main

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/PapilioVPN/node/bridge"
	"github.com/PapilioVPN/node/internal/engines"
	"github.com/PapilioVPN/node/internal/host"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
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
	go func() { done <- serve(ctx, socket, grpcSocket, manager) }()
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
	httpBridge, err := bridge.New(socket)
	if err != nil {
		t.Fatal(err)
	}
	defer httpBridge.CloseIdleConnections()
	conn, err := grpc.NewClient("unix://"+grpcSocket, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	grpcBridge, err := bridge.NewGRPC(conn)
	if err != nil {
		t.Fatal(err)
	}
	for _, reader := range []*bridge.Client{httpBridge, grpcBridge} {
		h, err := reader.Health(ctx)
		if err != nil || !h.Ready || h.Version != version {
			t.Fatalf("bridge health: %+v, %v", h, err)
		}
		stats, err := reader.Stats(ctx)
		if err != nil || !stats.Ready || stats.SampledAt.IsZero() || stats.MemTotal == 0 {
			t.Fatalf("bridge stats: %+v, %v", stats, err)
		}
		gotInfo, err := reader.Info(ctx)
		if err != nil || gotInfo.NodeVersion != version || gotInfo.Hostname != info.Hostname || gotInfo.Memory == nil ||
			gotInfo.Memory.Total != info.Memory.Total || !reflect.DeepEqual(gotInfo.Interfaces, info.Interfaces) {
			t.Fatalf("bridge info: %+v, %v", gotInfo, err)
		}
		gotEngines, err := reader.Engines(ctx)
		if err != nil || !reflect.DeepEqual(gotEngines, statuses) {
			t.Fatalf("bridge engines: %+v, %v", gotEngines, err)
		}
	}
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
