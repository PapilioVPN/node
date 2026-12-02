package domain

import (
	"errors"
)

var (
	ErrNotFound      = errors.New("Hysteria traffic identifier not found")
	ErrInvalid       = errors.New("invalid Hysteria statistics request")
	ErrInactive      = errors.New("Hysteria execution ended")
	ErrCapacity      = errors.New("Hysteria statistics concurrency limit reached")
	ErrTooLarge      = errors.New("Hysteria statistics snapshot is too large")
	ErrUnavailable   = errors.New("Hysteria Traffic Stats API unavailable")
	ErrEffectUnknown = errors.New("Hysteria mutation effect is unknown")
)
