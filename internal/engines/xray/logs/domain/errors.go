package domain

import (
	"errors"
)

var (
	ErrNotFound = errors.New("xray instance not found")
	ErrInactive = errors.New("xray instance has no active execution")
	ErrCapacity = errors.New("xray log subscription limit reached")
)
