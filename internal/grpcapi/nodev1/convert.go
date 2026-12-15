package nodev1

import (
	"time"

	"github.com/PapilioVPN/node/v2/internal/host"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func timestamp(value time.Time) *timestamppb.Timestamp {
	if value.IsZero() {
		return nil
	}
	return timestamppb.New(value)
}

func EncodeHealth(value host.Health) *HealthResponse {
	return &HealthResponse{NodeVersion: value.Version, Ready: value.Ready, SampledAt: timestamp(value.SampledAt)}
}

func EncodeStats(value host.Stats) *StatsResponse {
	return &StatsResponse{
		SampleAvailable: value.Ready, SampledAt: timestamp(value.SampledAt),
		MemTotal: value.MemTotal, MemUsed: value.MemUsed, CpuCores: value.CPUCores, CpuUsage: value.CPUUsage,
		IncomingBandwidthSpeed: value.IncomingBandwidthSpeed, OutgoingBandwidthSpeed: value.OutgoingBandwidthSpeed,
	}
}

func EncodeInfo(value host.Info) *InfoResponse {
	result := &InfoResponse{
		NodeVersion: value.NodeVersion, Os: value.OS, Architecture: value.Architecture,
		Hostname: value.Hostname, Platform: value.Platform, PlatformVersion: value.PlatformVer,
		KernelVersion: value.Kernel, KernelArchitecture: value.KernelArch,
		VirtualizationSystem: value.VirtSystem, VirtualizationRole: value.VirtRole,
		BootTime: timestamp(value.BootTime), UptimeSeconds: value.Uptime, CpuModel: value.CPUModel, LogicalCpus: value.CPUs,
		Memory: encodeCapacity(value.Memory), Swap: encodeCapacity(value.Swap), RootDisk: encodeCapacity(value.RootDisk),
		DockerCliAvailable: value.DockerCLI, TunDevicePresent: value.TUNDevice, Unavailable: value.Unavailable,
	}
	if value.Load != nil {
		result.Load = &Load{One: value.Load.One, Five: value.Load.Five, Fifteen: value.Load.Fifteen}
	}
	for _, entry := range value.Filesystems {
		result.Filesystems = append(result.Filesystems, &Filesystem{
			Device: entry.Device, Path: entry.Path, Type: entry.Type, ReadOnly: entry.ReadOnly,
		})
	}
	for _, entry := range value.Interfaces {
		result.Interfaces = append(result.Interfaces, &Interface{
			Name: entry.Name, Mac: entry.MAC, Mtu: int32(entry.MTU), Up: entry.Up,
			Loopback: entry.Loopback, Addresses: entry.Addresses,
		})
	}
	return result
}

func encodeCapacity(value *host.Capacity) *Capacity {
	if value == nil {
		return nil
	}
	return &Capacity{TotalBytes: value.Total, UsedBytes: value.Used, AvailableBytes: value.Free}
}

func EncodeEngines(values []host.Engine) *EnginesResponse {
	result := &EnginesResponse{Engines: make([]*Engine, 0, len(values))}
	for _, value := range values {
		result.Engines = append(result.Engines, &Engine{
			Name: value.Name, SupportedVersion: value.SupportedVersion, InstalledVersion: value.InstalledVersion,
			NodeVersion: value.NodeVersion, Reachable: value.Reachable, Started: value.Started,
			CoreVersion: value.CoreVersion, ExecutionId: value.ExecutionID, Issue: value.Issue,
		})
	}
	return result
}
