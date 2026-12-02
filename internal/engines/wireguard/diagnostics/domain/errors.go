package domain

import (
	"errors"
)

var ErrCapacity = errors.New("wireguard log subscriber limit reached")
