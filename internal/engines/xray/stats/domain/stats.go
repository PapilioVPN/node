package domain

import "errors"

var (
	ErrNoBackend = errors.New("backend not initialized")
	ErrStopped   = errors.New("core is not started yet")
)

// Stats is one Xray Go runtime observation. Uptime is seconds, PauseTotalNs
// is nanoseconds, and Alloc, TotalAlloc and Sys are bytes.
type Stats struct {
	NumGoroutine uint32
	NumGC        uint32
	Alloc        uint64
	TotalAlloc   uint64
	Sys          uint64
	Mallocs      uint64
	Frees        uint64
	LiveObjects  uint64
	PauseTotalNs uint64
	Uptime       uint32
}
