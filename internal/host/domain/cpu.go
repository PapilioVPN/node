package domain

import "time"

type CPUSample struct {
	BusyPercent  float64
	StealPercent float64
	HasSteal     bool
	Window       time.Duration
	ObservedAt   time.Time
}
