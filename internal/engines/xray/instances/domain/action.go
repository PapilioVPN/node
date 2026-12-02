package domain

type StartAction string

const (
	Started                   StartAction = "started"
	Heartbeat                 StartAction = "heartbeat"
	Restarted                 StartAction = "restarted"
	Recovered                 StartAction = "recovered"
	LiveUpdated               StartAction = "live_updated"
	RestartedAfterLiveFailure StartAction = "restarted_after_live_failure"
	LiveUpdateFailed          StartAction = "live_update_failed"
)
