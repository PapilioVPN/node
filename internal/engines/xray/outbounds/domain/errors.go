package domain

import (
	"errors"
)

var (
	ErrInvalid     = errors.New("invalid Xray outbound health request")
	ErrNotFound    = errors.New("Xray instance not found")
	ErrDisabled    = errors.New("Xray ordinary Observatory is unavailable for this execution")
	ErrBusy        = errors.New("too many Xray outbound health requests")
	ErrTooLarge    = errors.New("Xray outbound observation exceeds the response limit")
	ErrUnavailable = errors.New("Xray outbound health unavailable")
)
