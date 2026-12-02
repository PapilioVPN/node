package domain

import (
	"errors"
)

var (
	ErrPeerDeltaStreamBusy = errors.New("wireguard delta stream is busy")
	ErrPeerDeltaStreamSize = errors.New("wireguard delta stream exceeds its size limit")
)

var (
	ErrConflict    = errors.New("wireguard interface is in use")
	ErrInvalid     = errors.New("invalid wireguard configuration")
	ErrTooLarge    = errors.New("wireguard configuration exceeds 1 MiB")
	ErrUnconfirmed = errors.New("wireguard configuration outcome could not be confirmed")
)

var (
	ErrNotFound    = errors.New("wireguard interface not found")
	ErrBusy        = errors.New("wireguard interface reader is busy")
	ErrUnavailable = errors.New("wireguard interface status is unavailable")
)
