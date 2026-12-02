package domain

type Snapshot struct {
	UptimeSeconds *uint64
	CPU           *CPUSample
	LogicalCPUs   uint32
	Network       *NetworkSample
	Memory        *MemorySnapshot
	Storage       *StorageSnapshot
}
