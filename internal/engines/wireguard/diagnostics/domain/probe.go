package domain

import (
	"time"
)

type ProbeResult struct {
	Reachable          bool      `json:"reachable"`
	HTTPStatus         int       `json:"http_status,omitempty"`
	ElapsedNanoseconds uint64    `json:"elapsed_nanoseconds,string"`
	ObservedAt         time.Time `json:"observed_at"`
}
