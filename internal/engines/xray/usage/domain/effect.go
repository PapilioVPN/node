package domain

type ResetEffect string

const (
	ResetAcknowledged ResetEffect = "acknowledged"
	ResetMissing      ResetEffect = "missing"
	ResetNotApplied   ResetEffect = "not_applied"
	ResetUnknown      ResetEffect = "unknown"
	ResetNotAttempted ResetEffect = "not_attempted"
)
