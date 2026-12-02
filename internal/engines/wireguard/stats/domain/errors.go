package domain

import (
	"errors"
)

var ErrLinkResetDisabled = errors.New("wireguard link usage reset requires managed mode")

var (
	ErrInvalidPeerKey = errors.New("invalid wireguard peer public key")
	ErrPeerNotFound   = errors.New("wireguard peer not found")
	ErrResetDisabled  = errors.New("wireguard peer traffic reset requires managed mode")
	ErrResetCapacity  = errors.New("wireguard peer traffic reset capacity reached")
)
