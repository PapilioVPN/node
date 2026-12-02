package domain

import (
	"errors"
)

var ErrCapacity = errors.New("Hysteria log subscription limit reached")

var ErrInactive = errors.New("Hysteria execution ended")
