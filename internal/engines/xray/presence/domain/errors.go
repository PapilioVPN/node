package domain

import (
	"errors"
)

var (
	ErrInvalid     = errors.New("invalid Xray online statistics request")
	ErrNotFound    = errors.New("Xray online IP observation not found")
	ErrBusy        = errors.New("too many Xray online statistics requests")
	ErrTooLarge    = errors.New("Xray online statistics list exceeds the response limit")
	ErrUnavailable = errors.New("Xray online statistics unavailable")
)
