package domain

import (
	"errors"
)

var (
	ErrPrefixConflict = errors.New("wireguard prefix belongs to a peer outside the requested changes")
	ErrCapacity       = errors.New("wireguard interface would exceed 1000 managed peers")
)

var (
	ErrInvalid     = errors.New("invalid wireguard peer set")
	ErrTooMany     = errors.New("wireguard peer set exceeds 1000 peers")
	ErrUnconfirmed = errors.New("wireguard peer sync outcome could not be confirmed")
)
