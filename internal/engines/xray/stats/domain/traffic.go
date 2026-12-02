package domain

import "errors"

var (
	ErrTrafficSelection = errors.New("invalid traffic selection")
	ErrResetBusy        = errors.New("another traffic reset is in progress")
	ErrResetTargets     = errors.New("invalid counter discovery; reset not applied")
	ErrResetLimit       = errors.New("traffic reset exceeds 1024 counters")
	ErrResetIncomplete  = errors.New("traffic reset incomplete; counters may have changed")
)

type Scope uint8

const (
	Outbound Scope = iota + 1
	Inbound
	User
)

type Direction string

const (
	Uplink   Direction = "uplink"
	Downlink Direction = "downlink"
)

type TrafficRequest struct {
	Scope Scope
	Name  string // Empty means all entities of the scope.
	Reset bool
}

type Counter struct {
	Name      string
	Direction Direction
	Bytes     int64
}
