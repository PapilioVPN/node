package hoststats

import (
	"testing"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/net"
)

func TestReferenceCPUAndNetworkSemantics(t *testing.T) {
	before := cpu.TimesStat{User: 10, Idle: 90}
	after := cpu.TimesStat{User: 20, Idle: 160, Iowait: 10, Steal: 10}
	if got := cpuUsage(before, after); got != 30 {
		t.Fatalf("CPU includes I/O wait and steal: %v", got)
	}
	first := []net.IOCountersStat{
		{Name: "lo", BytesRecv: 1, BytesSent: 1},
		{Name: "eth0", BytesRecv: 200, BytesSent: 500},
		{Name: "eth1", BytesRecv: 500, BytesSent: 500},
	}
	second := []net.IOCountersStat{
		{Name: "lo", BytesRecv: 10000, BytesSent: 10000},
		{Name: "eth0", BytesRecv: 217, BytesSent: 10},
		{Name: "new", BytesRecv: 10000, BytesSent: 10000},
	}
	rx, tx := networkDelta(first, second)
	if rx != 17 || tx != 10 {
		t.Fatalf("expected unchanged interfaces, exclude loopback, and counter reset: %d / %d", rx, tx)
	}
}
