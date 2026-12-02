package domain

type Outcome string

const (
	Confirmed  Outcome = "confirmed"
	Partial    Outcome = "partial"
	Unknown    Outcome = "unknown"
	NotApplied Outcome = "not_applied"
)
