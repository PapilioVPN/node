// Package host defines the host management responses shared by the daemon and Bridge.
package host

import "time"

type Info struct {
	NodeVersion  string       `json:"node_version"`
	OS           string       `json:"os"`
	Architecture string       `json:"architecture"`
	Hostname     string       `json:"hostname,omitempty"`
	Platform     string       `json:"platform,omitempty"`
	PlatformVer  string       `json:"platform_version,omitempty"`
	Kernel       string       `json:"kernel_version,omitempty"`
	KernelArch   string       `json:"kernel_architecture,omitempty"`
	VirtSystem   string       `json:"virtualization_system,omitempty"`
	VirtRole     string       `json:"virtualization_role,omitempty"`
	BootTime     time.Time    `json:"boot_time,omitzero"`
	Uptime       uint64       `json:"uptime_seconds"`
	CPUModel     string       `json:"cpu_model,omitempty"`
	CPUs         uint64       `json:"logical_cpus,omitempty"`
	Load         *Load        `json:"load,omitempty"`
	Memory       *Capacity    `json:"memory,omitempty"`
	Swap         *Capacity    `json:"swap,omitempty"`
	RootDisk     *Capacity    `json:"root_disk,omitempty"`
	Filesystems  []Filesystem `json:"filesystems"`
	Interfaces   []Interface  `json:"interfaces"`
	DockerCLI    bool         `json:"docker_cli_available"`
	TUNDevice    bool         `json:"tun_device_present"`
	Unavailable  []string     `json:"unavailable,omitempty"`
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

type Load struct {
	One     float64 `json:"load1"`
	Five    float64 `json:"load5"`
	Fifteen float64 `json:"load15"`
}

type Health struct {
	Version   string    `json:"node_version"`
	Ready     bool      `json:"ready"`
	SampledAt time.Time `json:"sampled_at,omitzero"`
}

type Stats struct {
	Ready                  bool      `json:"sample_available"`
	SampledAt              time.Time `json:"sampled_at,omitzero"`
	MemTotal               uint64    `json:"mem_total,string"`
	MemUsed                uint64    `json:"mem_used,string"`
	CPUCores               uint64    `json:"cpu_cores"`
	CPUUsage               float64   `json:"cpu_usage"`
	IncomingBandwidthSpeed uint64    `json:"incoming_bandwidth_speed,string"`
	OutgoingBandwidthSpeed uint64    `json:"outgoing_bandwidth_speed,string"`
}

type Engine struct {
	Name             string `json:"name"`
	SupportedVersion string `json:"supported_version"`
	InstalledVersion string `json:"installed_version,omitempty"`
	NodeVersion      string `json:"node_version,omitempty"`
	Reachable        bool   `json:"reachable"`
	Started          *bool  `json:"started,omitempty"`
	CoreVersion      string `json:"core_version,omitempty"`
	ExecutionID      string `json:"execution_id,omitempty"`
	Issue            string `json:"issue,omitempty"`
}
