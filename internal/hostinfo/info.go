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

	"github.com/PapilioVPN/node/v2/internal/host"
	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	systemhost "github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/load"
	"github.com/shirou/gopsutil/v4/mem"
)

func Read(ctx context.Context, version string) host.Info {
	info := host.Info{
		NodeVersion: version, OS: runtime.GOOS, Architecture: runtime.GOARCH,
		Filesystems: []host.Filesystem{}, Interfaces: []host.Interface{},
	}
	if system, err := systemhost.InfoWithContext(ctx); err == nil {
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
		info.Load = &host.Load{One: average.Load1, Five: average.Load5, Fifteen: average.Load15}
	} else {
		info.Unavailable = append(info.Unavailable, "load")
	}
	if memory, err := mem.VirtualMemoryWithContext(ctx); err == nil {
		info.Memory = &host.Capacity{Total: memory.Total, Used: memory.Used, Free: memory.Available}
	} else {
		info.Unavailable = append(info.Unavailable, "memory")
	}
	if swap, err := mem.SwapMemoryWithContext(ctx); err == nil {
		info.Swap = &host.Capacity{Total: swap.Total, Used: swap.Used, Free: swap.Free}
	} else {
		info.Unavailable = append(info.Unavailable, "swap")
	}
	if root, err := disk.UsageWithContext(ctx, "/"); err == nil {
		info.RootDisk = &host.Capacity{Total: root.Total, Used: root.Used, Free: root.Free}
	} else {
		info.Unavailable = append(info.Unavailable, "root_disk")
	}
	if mounts, err := disk.PartitionsWithContext(ctx, false); err == nil {
		for _, mount := range mounts {
			info.Filesystems = append(info.Filesystems, host.Filesystem{
				Device: mount.Device, Path: mount.Mountpoint, Type: mount.Fstype,
				ReadOnly: slices.Contains(mount.Opts, "ro"),
			})
		}
	} else {
		info.Unavailable = append(info.Unavailable, "filesystems")
	}
	info.Interfaces, info.Unavailable = readInterfaces(info.Unavailable)
	_, err := exec.LookPath("docker")
	info.DockerCLI = err == nil
	tun, err := os.Stat("/dev/net/tun")
	info.TUNDevice = err == nil && tun.Mode()&os.ModeCharDevice != 0
	return info
}

func readInterfaces(unavailable []string) ([]host.Interface, []string) {
	result := []host.Interface{}
	interfaces, err := net.Interfaces()
	if err != nil {
		unavailable = append(unavailable, "interfaces")
	}
	for _, iface := range interfaces {
		entry := host.Interface{
			Name: iface.Name, MAC: iface.HardwareAddr.String(), MTU: iface.MTU, Up: iface.Flags&net.FlagUp != 0,
			Loopback: iface.Flags&net.FlagLoopback != 0, Addresses: []string{},
		}
		addresses, err := iface.Addrs()
		if err != nil {
			unavailable = append(unavailable, "interface_addresses:"+iface.Name)
		}
		for _, address := range addresses {
			entry.Addresses = append(entry.Addresses, address.String())
		}
		result = append(result, entry)
	}
	return result, unavailable
}
