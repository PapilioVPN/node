package services

import (
	"context"
	"errors"
	"math"
	"sync/atomic"
	"time"

	"github.com/PapilioVPN/node/internal/host/domain"
)

const (
	window  = time.Second
	refresh = 1500 * time.Millisecond
)

var (
	ErrNoBackend      = errors.New("backend not initialized")
	ErrBackendStopped = errors.New("core is not started yet")
)

// Backend supplies the active engine state and uptime in seconds.
type Backend interface {
	Started() bool
	Uptime(context.Context) (uint64, error)
}

// Source supplies host observations to the sampler.
type Source interface {
	Read(context.Context) (domain.Reading, error)
	Memory(context.Context) (domain.Memory, error)
	Cores(context.Context) (uint64, error)
}

// Stats serves the latest complete sample while one Run owns native reads.
type Stats struct {
	source  Source
	backend func() Backend
	latest  atomic.Pointer[domain.Stats]
}

func NewStats(source Source, backend func() Backend) *Stats {
	return &Stats{source: source, backend: backend}
}

// Get returns the last host sample together with the active engine uptime.
func (s *Stats) Get(ctx context.Context) (domain.Stats, error) {
	if s.backend == nil {
		return domain.Stats{}, ErrNoBackend
	}
	backend := s.backend()
	if backend == nil {
		return domain.Stats{}, ErrNoBackend
	}
	if !backend.Started() {
		return domain.Stats{}, ErrBackendStopped
	}
	var result domain.Stats
	if stats := s.latest.Load(); stats != nil {
		result = *stats
	}
	if uptime, err := backend.Uptime(ctx); err == nil {
		result.Uptime = uptime
	}
	return result, nil
}

// Run publishes complete one-second windows every 1.5 seconds.
func (s *Stats) Run(ctx context.Context) {
	ticks := time.NewTicker(refresh)
	defer ticks.Stop()
	var cores uint64
	for ctx.Err() == nil {
		if cores == 0 {
			cores, _ = s.source.Cores(ctx)
		}
		if cores != 0 && ctx.Err() == nil {
			s.sample(ctx, cores)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticks.C:
		}
	}
}

func (s *Stats) sample(ctx context.Context, cores uint64) {
	memory, err := s.source.Memory(ctx)
	if err != nil || ctx.Err() != nil {
		return
	}
	first, err := s.source.Read(ctx)
	if err != nil {
		return
	}
	timer := time.NewTimer(window)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return
	case <-timer.C:
	}
	if ctx.Err() != nil {
		return
	}
	last, err := s.source.Read(ctx)
	if err != nil || ctx.Err() != nil {
		return
	}
	stats := summarize(memory, first, last, cores)
	s.latest.Store(&stats)
}

func summarize(memory domain.Memory, first, last domain.Reading, cores uint64) domain.Stats {
	out := domain.Stats{MemTotal: memory.Total, MemUsed: memory.Used, CPUCores: cores}
	if busy := last.CPUBusy - first.CPUBusy; busy > 0 {
		out.CPUUsage = 100
		if total := last.CPUTotal - first.CPUTotal; total > 0 {
			out.CPUUsage = math.Min(100, busy/total*100)
		}
	}
	before := make(map[string]domain.Traffic, len(first.Links))
	for _, link := range first.Links {
		before[link.Name] = link
	}
	for _, current := range last.Links {
		if previous, ok := before[current.Name]; ok {
			out.Incoming += delta(previous.Rx, current.Rx)
			out.Outgoing += delta(previous.Tx, current.Tx)
		}
	}
	return out
}

func delta(before, after uint64) uint64 {
	if after < before {
		return after
	}
	return after - before
}
