package domain

import (
	"time"
)

type Status struct {
	ID                  string
	State               State
	XrayVersion         string
	NodeVersion         string
	StartAction         StartAction
	LeaseExpiresAt      time.Time
	AppliedConfigSHA256 string
}
