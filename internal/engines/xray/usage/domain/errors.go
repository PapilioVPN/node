package domain

import (
	"errors"
)

var (
	ErrInvalid     = errors.New("invalid Xray traffic selector")
	ErrNotFound    = errors.New("Xray traffic counters not found")
	ErrBusy        = errors.New("too many concurrent Xray traffic reads")
	ErrTooLarge    = errors.New("Xray traffic response exceeds the size limit")
	ErrUnavailable = errors.New("Xray traffic counters unavailable")
)

var (
	ErrResetDisabled = errors.New("Xray traffic reset is disabled")
	ErrResetBusy     = errors.New("too many concurrent Xray traffic resets")
	ErrResetUnknown  = errors.New("Xray traffic reset outcome is unknown")
)
