package domain

import "time"

type NetworkSample struct {
	RXBytesPerSecond uint64
	TXBytesPerSecond uint64
	WindowMillis     uint64
	ObservedAt       time.Time
}
