package domain

import (
	"time"
)

type Event struct {
	Sequence uint64    `json:"sequence,string"`
	At       time.Time `json:"at"`
	Kind     string    `json:"kind"`
}
