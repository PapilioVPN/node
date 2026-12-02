package domain

type StartFailureReason string

const (
	LaunchFailed          StartFailureReason = "launch_failed"
	ExitedBeforeReady     StartFailureReason = "exited_before_ready"
	ReadinessTimeout      StartFailureReason = "readiness_timeout"
	ReadinessFailed       StartFailureReason = "readiness_failed"
	ConfigRejected        StartFailureReason = "config_rejected"
	ConfigCheckFailed     StartFailureReason = "config_check_failed"
	InitialAccountsFailed StartFailureReason = "initial_accounts_failed"
	LiveApplyFailed       StartFailureReason = "live_apply_failed"
)
