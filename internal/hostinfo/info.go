// Package hostinfo reads host inventory on demand.
package hostinfo

import (
	"context"
	"net"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/load"
	"github.com/shirou/gopsutil/v4/mem"
)

type Info struct {
	NodeVersion  string        `json:"node_version"`
	OS           string        `json:"os"`
	Architecture string        `json:"architecture"`
	Hostname     string        `json:"hostname,omitempty"`
	Platform     string        `json:"platform,omitempty"`
	PlatformVer  string        `json:"platform_version,omitempty"`
	Kernel       string        `json:"kernel_version,omitempty"`
	KernelArch   string        `json:"kernel_architecture,omitempty"`
	VirtSystem   string        `json:"virtualization_system,omitempty"`
	VirtRole     string        `json:"virtualization_role,omitempty"`
	BootTime     time.Time     `json:"boot_time,omitzero"`
	Uptime       uint64        `json:"uptime_seconds"`
	CPUModel     string        `json:"cpu_model,omitempty"`
	CPUs         uint64        `json:"logical_cpus,omitempty"`
	Load         *load.AvgStat `json:"load,omitempty"`
	Memory       *Capacity     `json:"memory,omitempty"`
	Swap         *Capacity     `json:"swap,omitempty"`
	RootDisk     *Capacity     `json:"root_disk,omitempty"`
	Filesystems  []Filesystem  `json:"filesystems"`
	Interfaces   []Interface   `json:"interfaces"`
	DockerCLI    bool          `json:"docker_cli_available"`
	TUNDevice    bool          `json:"tun_device_present"`
	Unavailable  []string      `json:"unavailable,omitempty"`
}

type Capacity struct {
	Total uint64 `json:"total_bytes,string"`
	Used  uint64 `json:"used_bytes,string"`
	Free  uint64 `json:"available_bytes,string"`
}

type Filesystem struct {
	Device   string `json:"device"`
	Path     string `json:"path"`
	Type     string `json:"type"`
	ReadOnly bool   `json:"read_only"`
}

type Interface struct {
	Name      string   `json:"name"`
	MAC       string   `json:"mac,omitempty"`
	MTU       int      `json:"mtu"`
	Up        bool     `json:"up"`
	Loopback  bool     `json:"loopback"`
	Addresses []string `json:"addresses"`
}

func Read(ctx context.Context, version string) Info {
	info := Info{
		NodeVersion: version, OS: runtime.GOOS, Architecture: runtime.GOARCH,
		Filesystems: []Filesystem{}, Interfaces: []Interface{},
	}
	if system, err := host.InfoWithContext(ctx); err == nil {
		info.Hostname, info.Platform, info.PlatformVer = system.Hostname, system.Platform, system.PlatformVersion
		info.Kernel, info.KernelArch, info.Uptime = system.KernelVersion, system.KernelArch, system.Uptime
		info.VirtSystem, info.VirtRole = system.VirtualizationSystem, system.VirtualizationRole
		if system.BootTime != 0 {
			info.BootTime = time.Unix(int64(system.BootTime), 0).UTC()
		}
	} else {
		info.Unavailable = append(info.Unavailable, "host")
	}
	if cpus, err := cpu.InfoWithContext(ctx); err == nil && len(cpus) > 0 {
		info.CPUModel, info.CPUs = cpus[0].ModelName, uint64(len(cpus))
	} else {
		info.Unavailable = append(info.Unavailable, "cpu")
	}
	if average, err := load.AvgWithContext(ctx); err == nil {
		info.Load = average
	} else {
		info.Unavailable = append(info.Unavailable, "load")
	}
	if memory, err := mem.VirtualMemoryWithContext(ctx); err == nil {
		info.Memory = &Capacity{Total: memory.Total, Used: memory.Used, Free: memory.Available}
	} else {
		info.Unavailable = append(info.Unavailable, "memory")
	}
	if swap, err := mem.SwapMemoryWithContext(ctx); err == nil {
		info.Swap = &Capacity{Total: swap.Total, Used: swap.Used, Free: swap.Free}
	} else {
		info.Unavailable = append(info.Unavailable, "swap")
	}
	if root, err := disk.UsageWithContext(ctx, "/"); err == nil {
		info.RootDisk = &Capacity{Total: root.Total, Used: root.Used, Free: root.Free}
	} else {
		info.Unavailable = append(info.Unavailable, "root_disk")
	}
	if mounts, err := disk.PartitionsWithContext(ctx, false); err == nil {
		for _, mount := range mounts {
			info.Filesystems = append(info.Filesystems, Filesystem{
				Device: mount.Device, Path: mount.Mountpoint, Type: mount.Fstype,
				ReadOnly: slices.Contains(mount.Opts, "ro"),
			})
		}
	} else {
		info.Unavailable = append(info.Unavailable, "filesystems")
	}
	info.readInterfaces()
	_, err := exec.LookPath("docker")
	info.DockerCLI = err == nil
	tun, err := os.Stat("/dev/net/tun")
	info.TUNDevice = err == nil && tun.Mode()&os.ModeCharDevice != 0
	return info
}

func (info *Info) readInterfaces() {
	interfaces, err := net.Interfaces()
	if err != nil {
		info.Unavailable = append(info.Unavailable, "interfaces")
	}
	for _, iface := range interfaces {
		entry := Interface{
			Name: iface.Name, MAC: iface.HardwareAddr.String(), MTU: iface.MTU, Up: iface.Flags&net.FlagUp != 0,
			Loopback: iface.Flags&net.FlagLoopback != 0, Addresses: []string{},
		}
		addresses, err := iface.Addrs()
		if err != nil {
			info.Unavailable = append(info.Unavailable, "interface_addresses:"+iface.Name)
		}
		for _, address := range addresses {
			entry.Addresses = append(entry.Addresses, address.String())
		}
		info.Interfaces = append(info.Interfaces, entry)
	}
}
