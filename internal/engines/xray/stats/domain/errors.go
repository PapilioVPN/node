package domain

import (
	"errors"
)

var (
	ErrUnavailable = errors.New("xray runtime statistics unavailable")
	ErrBusy        = errors.New("too many concurrent xray statistics reads")
)
