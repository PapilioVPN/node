// Package hoststats owns the host sampler, independently of any engine.
package hoststats

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/mem"
	"github.com/shirou/gopsutil/v4/net"
)

const (
	refreshEvery = 1500 * time.Millisecond
	sampleWindow = time.Second
)

type Reading struct {
	Ready                  bool      `json:"sample_available"`
	SampledAt              time.Time `json:"sampled_at,omitzero"`
	MemTotal               uint64    `json:"mem_total,string"`
	MemUsed                uint64    `json:"mem_used,string"`
	CPUCores               uint64    `json:"cpu_cores"`
	CPUUsage               float64   `json:"cpu_usage"`
	IncomingBandwidthSpeed uint64    `json:"incoming_bandwidth_speed,string"`
	OutgoingBandwidthSpeed uint64    `json:"outgoing_bandwidth_speed,string"`
}

type Sampler struct {
	last atomic.Pointer[Reading]
}

// Latest is a memory-only read. An empty reading means the sampler has not
// yet completed a window rather than a measured zero.
func (s *Sampler) Latest() Reading {
	if p := s.last.Load(); p != nil {
		return *p
	}
	return Reading{}
}

// Run owns all host I/O until ctx ends. Start one Run per sampler.
func (s *Sampler) Run(ctx context.Context) {
	tick := time.NewTicker(refreshEvery)
	defer tick.Stop()
	var cores uint64
	for ctx.Err() == nil {
		if cores == 0 {
			n, err := cpu.CountsWithContext(ctx, true)
			if err == nil && n > 0 {
				cores = uint64(n)
			}
		}
		if cores != 0 {
			if result, err := sample(ctx, cores); err == nil {
				s.last.Store(&result)
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

func sample(ctx context.Context, cores uint64) (Reading, error) {
	memory, err := mem.VirtualMemoryWithContext(ctx)
	if err != nil {
		return Reading{}, err
	}
	beforeCPU, err := cpu.TimesWithContext(ctx, false)
	if err != nil {
		return Reading{}, err
	}
	beforeNet, err := net.IOCountersWithContext(ctx, true)
	if err != nil {
		return Reading{}, err
	}
	timer := time.NewTimer(sampleWindow)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return Reading{}, ctx.Err()
	case <-timer.C:
	}
	afterCPU, err := cpu.TimesWithContext(ctx, false)
	if err != nil {
		return Reading{}, err
	}
	afterNet, err := net.IOCountersWithContext(ctx, true)
	if err != nil {
		return Reading{}, err
	}
	if len(beforeCPU) == 0 || len(afterCPU) == 0 {
		return Reading{}, fmt.Errorf("host CPU counter unavailable")
	}
	rx, tx := networkDelta(beforeNet, afterNet)
	return Reading{
		Ready: true, SampledAt: time.Now().UTC(), MemTotal: memory.Total, MemUsed: memory.Used,
		CPUCores: cores, CPUUsage: cpuUsage(beforeCPU[0], afterCPU[0]),
		IncomingBandwidthSpeed: rx, OutgoingBandwidthSpeed: tx,
	}, nil
}
