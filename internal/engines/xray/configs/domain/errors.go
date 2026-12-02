package domain

import (
	"errors"
)

var (
	ErrNotFound = errors.New("xray instance not found")
	ErrBusy     = errors.New("xray configuration validation is already running")
	ErrFailed   = errors.New("xray configuration validation could not finish")
)
