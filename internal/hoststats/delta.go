package hoststats

import (
	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/net"
)

// The reference treats I/O wait and steal as busy.
func busy(s cpu.TimesStat) float64 {
	return s.User + s.System + s.Nice + s.Iowait + s.Irq + s.Softirq + s.Steal
}

func cpuUsage(before, after cpu.TimesStat) float64 {
	delta := busy(after) - busy(before)
	if delta <= 0 {
		return 0
	}
	total := delta + after.Idle - before.Idle
	if total <= 0 {
		return 100
	}
	return min(100, delta/total*100)
}

func networkDelta(before, after []net.IOCountersStat) (rx, tx uint64) {
	byName := make(map[string]net.IOCountersStat, len(before))
	for _, prior := range before {
		if prior.Name != "lo" {
			byName[prior.Name] = prior
		}
	}
	for _, current := range after {
		if prior, ok := byName[current.Name]; ok {
			rx += delta(prior.BytesRecv, current.BytesRecv)
			tx += delta(prior.BytesSent, current.BytesSent)
		}
	}
	return rx, tx
}

func delta(before, after uint64) uint64 {
	if after < before {
		return after
	}
	return after - before
}
