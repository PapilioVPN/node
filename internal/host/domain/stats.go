package domain

// Stats is the last complete host observation.
type Stats struct {
	MemTotal uint64
	MemUsed  uint64
	CPUCores uint64
	CPUUsage float64
	Incoming uint64
	Outgoing uint64
	Uptime   uint64
}

// Memory reports total and used bytes at the start of a window.
type Memory struct {
	Total uint64
	Used  uint64
}

// Reading is one endpoint of a CPU and network sampling window.
type Reading struct {
	CPUTotal float64
	CPUBusy  float64
	Links    []Traffic
}

// Traffic contains interface byte counters.
type Traffic struct {
	Name string
	Rx   uint64
	Tx   uint64
}
