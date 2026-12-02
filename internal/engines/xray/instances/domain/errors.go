package domain

import (
	"errors"
)

var (
	ErrNotFound    = errors.New("xray instance not found")
	ErrBusy        = errors.New("xray instance is changing state")
	ErrNotReady    = errors.New("xray instance is not ready")
	ErrUnavailable = errors.New("xray instance manager is shutting down")
	ErrStartFailed = errors.New("xray failed to start")
	ErrStopFailed  = errors.New("xray failed to stop")
)

type StartError struct {
	Reason   StartFailureReason
	ExitCode *int32
	Cause    error
}

func (err *StartError) Error() string { return ErrStartFailed.Error() }

func (err *StartError) Is(target error) bool { return target == ErrStartFailed }

func (err *StartError) Unwrap() error { return err.Cause }

var ErrInvalidStart = errors.New("invalid xray start request")
