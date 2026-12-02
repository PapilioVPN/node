package domain

import (
	"time"
)

type Usage struct {
	PublicKey [32]byte
	Counters
}

type Sample struct {
	SampledAt  time.Time
	Incomplete bool
}

type Single struct {
	Sample
	Peer Usage
}

type Collection struct {
	Sample
	Peers []Usage
}
