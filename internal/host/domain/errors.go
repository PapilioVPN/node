package domain

import "errors"

var (
	ErrNoBackend      = errors.New("backend not initialized")
	ErrBackendStopped = errors.New("core is not started yet")
)
