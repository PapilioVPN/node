package domain

type StartAction string

const (
	Started   StartAction = "started"
	Heartbeat StartAction = "heartbeat"
	Restarted StartAction = "restarted"
	Recovered StartAction = "recovered"
)
