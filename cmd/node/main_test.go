package main

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/PapilioVPN/node/internal/hoststats"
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
	done := make(chan error, 1)
	go func() { done <- serve(ctx, socket) }()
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
	var sample hoststats.Reading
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
	cancel()
	err = <-done
	joined = true
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(socket); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("daemon socket survived shutdown: %v", err)
	}
}
