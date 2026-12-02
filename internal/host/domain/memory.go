package domain

type MemorySnapshot struct {
	TotalBytes     uint64
	AvailableBytes *uint64
	UsedBytes      *uint64
	SwapTotalBytes uint64
	SwapFreeBytes  uint64
}
