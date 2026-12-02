package domain

import (
	"time"
)

type RuntimeStats struct {
	Goroutines         int
	GCCount            uint32
	HeapBytes          uint64
	AllocatedBytes     uint64
	SystemBytes        uint64
	Allocations        uint64
	Frees              uint64
	LiveObjects        uint64
	GCPauseNanoseconds uint64
	StartedAt          time.Time
}

func (stats RuntimeStats) Uptime() *uint64 {
	if stats.StartedAt.IsZero() {
		return nil
	}
	seconds := uint64(max(time.Since(stats.StartedAt), 0) / time.Second)
	return &seconds
}
