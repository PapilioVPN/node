package services

import (
	"context"
	"runtime"
	"time"

	diagnosticsdomain "github.com/PapilioVPN/node/internal/engines/wireguard/diagnostics/domain"
	"github.com/PapilioVPN/node/internal/engines/wireguard/interfaces/domain"
)

type Runtime struct {
	scope func(context.Context, string) (time.Time, error)
}

func (service *Runtime) Bind(scope func(context.Context, string) (time.Time, error)) {
	service.scope = scope
}

func (service *Runtime) ConfirmedSince(ctx context.Context, name string) (time.Time, error) {
	if service.scope == nil {
		return time.Time{}, domain.ErrUnavailable
	}
	return service.scope(ctx, name)
}

func (service *Runtime) Read(ctx context.Context, name string) (diagnosticsdomain.RuntimeStats, error) {
	startedAt, err := service.ConfirmedSince(ctx, name)
	if err != nil {
		return diagnosticsdomain.RuntimeStats{}, err
	}
	var memory runtime.MemStats
	runtime.ReadMemStats(&memory)
	if err := ctx.Err(); err != nil {
		return diagnosticsdomain.RuntimeStats{}, err
	}
	return diagnosticsdomain.RuntimeStats{Goroutines: runtime.NumGoroutine(), GCCount: memory.NumGC, HeapBytes: memory.Alloc,
		AllocatedBytes: memory.TotalAlloc, SystemBytes: memory.Sys, Allocations: memory.Mallocs, Frees: memory.Frees,
		LiveObjects: memory.Mallocs - memory.Frees, GCPauseNanoseconds: memory.PauseTotalNs, StartedAt: startedAt}, nil
}
