package domain

type Action uint8

const (
	Started Action = iota + 1
	Heartbeat
	Restarted
	Recovered
)
