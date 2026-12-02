package domain

type StorageSnapshot struct {
	Path           string
	TotalBytes     uint64
	UsedBytes      uint64
	AvailableBytes uint64
	ReadOnly       bool
}
