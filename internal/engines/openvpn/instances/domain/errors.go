package domain

import "errors"

var (
	ErrNotFound          = errors.New("openvpn instance not found")
	ErrBusy              = errors.New("openvpn instance is busy")
	ErrTooLarge          = errors.New("openvpn configuration exceeds 1 MiB")
	ErrSourceUnavailable = errors.New("openvpn configuration is unavailable")
	ErrRejected          = errors.New("openvpn configuration was rejected")
	ErrCheckFailed       = errors.New("openvpn configuration check failed")
	ErrStartFailed       = errors.New("openvpn failed to reach readiness")
	ErrStopFailed        = errors.New("openvpn stop could not be confirmed")
)

var (
	ErrNotReady         = errors.New("openvpn execution is not ready")
	ErrExecutionChanged = errors.New("openvpn execution changed")
	ErrSessionNotFound  = errors.New("openvpn session not found")
	ErrManagement       = errors.New("openvpn management is unavailable")
)
