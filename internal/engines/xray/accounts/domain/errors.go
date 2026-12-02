package domain

import (
	"errors"
)

var (
	ErrInvalid         = errors.New("invalid Xray account request")
	ErrInstanceMissing = errors.New("Xray instance not found")
	ErrInboundMissing  = errors.New("Xray inbound not found")
	ErrAccountMissing  = errors.New("Xray account not found")
	ErrProtocol        = errors.New("Xray inbound does not support the requested account protocol")
	ErrExists          = errors.New("Xray account email or authentication identity already exists")
	ErrAmbiguous       = errors.New("Xray inbound has conflicting configured accounts")
	ErrBusy            = errors.New("Xray account operation capacity reached")
	ErrTooLarge        = errors.New("Xray account inventory exceeds the supported limit")
	ErrUnavailable     = errors.New("Xray account operation unavailable")
	ErrUnknownEffect   = errors.New("Xray account mutation outcome unknown")
	ErrFenced          = errors.New("Xray account mutations require a new execution after an unknown outcome")
)

var (
	ErrRecoveryWrite         = errors.New("Xray account recovery state was not written")
	ErrRecoveryCommitUnknown = errors.New("Xray account recovery state durability is unknown")
)
