package domain

import (
	"crypto/sha256"
)

type Status struct {
	ID      string
	State   State
	Version string
	Action  Action
	Digest  *[sha256.Size]byte
}
