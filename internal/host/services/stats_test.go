package services

import (
	"context"
	"errors"
	"testing"

	"github.com/PapilioVPN/node/internal/host/domain"
)

func TestSummarize(t *testing.T) {
	first := domain.Reading{
		CPUTotal: 100, CPUBusy: 25,
		Links: []domain.Traffic{
			{Name: "eth0", Rx: 100, Tx: 150},
			{Name: "eth1", Rx: 800, Tx: 900},
			{Name: "gone", Rx: 1000, Tx: 1500},
		},
	}
	last := domain.Reading{
		CPUTotal: 200, CPUBusy: 50,
		Links: []domain.Traffic{
			{Name: "eth0", Rx: 200, Tx: 190},
			{Name: "eth1", Rx: 2, Tx: 3},
			{Name: "new", Rx: 300, Tx: 400},
		},
	}
	want := domain.Stats{MemTotal: 1200, MemUsed: 300, CPUCores: 8, CPUUsage: 25, Incoming: 102, Outgoing: 43}
	if got := summarize(domain.Memory{Total: 1200, Used: 300}, first, last, 8); got != want {
		t.Errorf("summarize = %+v, want %+v", got, want)
	}
}

func TestSummarizeCPUBounds(t *testing.T) {
	first := domain.Reading{CPUTotal: 100, CPUBusy: 25}
	for _, tt := range []struct {
		total, busy, want float64
	}{
		{100, 25, 0},
		{100, 30, 100},
		{101, 30, 100},
		{101, 10, 0},
	} {
		last := domain.Reading{CPUTotal: tt.total, CPUBusy: tt.busy}
		if got := summarize(domain.Memory{}, first, last, 8).CPUUsage; got != tt.want {
			t.Errorf("CPU sample (%v,%v) = %v, want %v", tt.total, tt.busy, got, tt.want)
		}
	}
}

func TestGetUsesBackendUptime(t *testing.T) {
	for _, tt := range []struct {
		name        string
		backend     Backend
		host        *domain.Stats
		wantUptime  uint64
		wantMem     uint64
		unavailable error
	}{
		{name: "missing", unavailable: ErrNoBackend},
		{name: "stopped", backend: backendStub{}, unavailable: ErrBackendStopped},
		{name: "cold sample", backend: backendStub{started: true, uptime: 42}, wantUptime: 42},
		{name: "ready", backend: backendStub{started: true, uptime: 44}, host: &domain.Stats{MemTotal: 1024}, wantUptime: 44, wantMem: 1024},
		{name: "uptime unavailable", backend: backendStub{started: true, err: errors.New("backend read")}, host: &domain.Stats{MemTotal: 1024}, wantMem: 1024},
	} {
		t.Run(tt.name, func(t *testing.T) {
			s := NewStats(nil, func() Backend { return tt.backend })
			s.latest.Store(tt.host)
			got, err := s.Get(t.Context())
			if !errors.Is(err, tt.unavailable) || got.Uptime != tt.wantUptime || got.MemTotal != tt.wantMem {
				t.Fatalf("Get = %+v, %v", got, err)
			}
		})
	}
}

type backendStub struct {
	started bool
	uptime  uint64
	err     error
}

func (b backendStub) Started() bool { return b.started }
func (b backendStub) Uptime(context.Context) (uint64, error) {
	return b.uptime, b.err
}
