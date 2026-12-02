package native

import (
	"context"
	"errors"

	"github.com/PapilioVPN/node/internal/host/domain"
	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/mem"
	"github.com/shirou/gopsutil/v4/net"
)

// Stats reads host data with the pinned native metrics SDK.
type Stats struct{}

func (Stats) Cores(ctx context.Context) (uint64, error) {
	n, err := cpu.CountsWithContext(ctx, true)
	if err != nil {
		return 0, err
	}
	return uint64(n), nil
}

func (Stats) Memory(ctx context.Context) (domain.Memory, error) {
	memory, err := mem.VirtualMemoryWithContext(ctx)
	if err != nil {
		return domain.Memory{}, err
	}
	return domain.Memory{Total: memory.Total, Used: memory.Used}, nil
}

func (Stats) Read(ctx context.Context) (domain.Reading, error) {
	cpus, err := cpu.TimesWithContext(ctx, false)
	if err != nil {
		return domain.Reading{}, err
	}
	if len(cpus) != 1 {
		return domain.Reading{}, errors.New("missing aggregate CPU counters")
	}
	links, err := net.IOCountersWithContext(ctx, true)
	if err != nil {
		return domain.Reading{}, err
	}
	c := cpus[0]
	busy := c.User + c.System + c.Nice + c.Iowait + c.Irq + c.Softirq + c.Steal
	out := domain.Reading{
		CPUTotal: busy + c.Idle,
		CPUBusy:  busy,
		Links:    make([]domain.Traffic, 0, len(links)),
	}
	for _, link := range links {
		if link.Name != "lo" {
			out.Links = append(out.Links, domain.Traffic{Name: link.Name, Rx: link.BytesRecv, Tx: link.BytesSent})
		}
	}
	return out, nil
}
