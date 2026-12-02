package domain

type Status string

const (
	Healthy  Status = "healthy"
	Failed   Status = "failed"
	NoSample Status = "no_sample"
)
