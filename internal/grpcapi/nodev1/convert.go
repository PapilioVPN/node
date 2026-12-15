package nodev1

import (
	"time"

	"github.com/PapilioVPN/node/internal/host"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func timestamp(value time.Time) *timestamppb.Timestamp {
	if value.IsZero() {
		return nil
	}
	return timestamppb.New(value)
}

func observation(value *timestamppb.Timestamp) time.Time {
	if value == nil {
		return time.Time{}
	}
	return value.AsTime()
}

func EncodeHealth(value host.Health) *HealthResponse {
	return &HealthResponse{NodeVersion: value.Version, Ready: value.Ready, SampledAt: timestamp(value.SampledAt)}
}

func DecodeHealth(value *HealthResponse) host.Health {
	return host.Health{Version: value.NodeVersion, Ready: value.Ready, SampledAt: observation(value.SampledAt)}
}

func EncodeStats(value host.Stats) *StatsResponse {
	return &StatsResponse{
		SampleAvailable: value.Ready, SampledAt: timestamp(value.SampledAt),
		MemTotal: value.MemTotal, MemUsed: value.MemUsed, CpuCores: value.CPUCores, CpuUsage: value.CPUUsage,
		IncomingBandwidthSpeed: value.IncomingBandwidthSpeed, OutgoingBandwidthSpeed: value.OutgoingBandwidthSpeed,
	}
}

func DecodeStats(value *StatsResponse) host.Stats {
	return host.Stats{
		Ready: value.SampleAvailable, SampledAt: observation(value.SampledAt),
		MemTotal: value.MemTotal, MemUsed: value.MemUsed, CPUCores: value.CpuCores, CPUUsage: value.CpuUsage,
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

func DecodeInfo(value *InfoResponse) host.Info {
	result := host.Info{
		NodeVersion: value.NodeVersion, OS: value.Os, Architecture: value.Architecture,
		Hostname: value.Hostname, Platform: value.Platform, PlatformVer: value.PlatformVersion,
		Kernel: value.KernelVersion, KernelArch: value.KernelArchitecture,
		VirtSystem: value.VirtualizationSystem, VirtRole: value.VirtualizationRole,
		BootTime: observation(value.BootTime), Uptime: value.UptimeSeconds, CPUModel: value.CpuModel, CPUs: value.LogicalCpus,
		Memory: decodeCapacity(value.Memory), Swap: decodeCapacity(value.Swap), RootDisk: decodeCapacity(value.RootDisk),
		DockerCLI: value.DockerCliAvailable, TUNDevice: value.TunDevicePresent, Unavailable: value.Unavailable,
		Filesystems: make([]host.Filesystem, 0, len(value.Filesystems)),
		Interfaces:  make([]host.Interface, 0, len(value.Interfaces)),
	}
	if value.Load != nil {
		result.Load = &host.Load{One: value.Load.One, Five: value.Load.Five, Fifteen: value.Load.Fifteen}
	}
	for _, entry := range value.Filesystems {
		result.Filesystems = append(result.Filesystems, host.Filesystem{
			Device: entry.Device, Path: entry.Path, Type: entry.Type, ReadOnly: entry.ReadOnly,
		})
	}
	for _, entry := range value.Interfaces {
		result.Interfaces = append(result.Interfaces, host.Interface{
			Name: entry.Name, MAC: entry.Mac, MTU: int(entry.Mtu), Up: entry.Up,
			Loopback: entry.Loopback, Addresses: append([]string{}, entry.Addresses...),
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

func decodeCapacity(value *Capacity) *host.Capacity {
	if value == nil {
		return nil
	}
	return &host.Capacity{Total: value.TotalBytes, Used: value.UsedBytes, Free: value.AvailableBytes}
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

func DecodeEngines(value *EnginesResponse) []host.Engine {
	result := make([]host.Engine, 0, len(value.Engines))
	for _, engine := range value.Engines {
		result = append(result, host.Engine{
			Name: engine.Name, SupportedVersion: engine.SupportedVersion, InstalledVersion: engine.InstalledVersion,
			NodeVersion: engine.NodeVersion, Reachable: engine.Reachable, Started: engine.Started,
			CoreVersion: engine.CoreVersion, ExecutionID: engine.ExecutionId, Issue: engine.Issue,
		})
	}
	return result
}
