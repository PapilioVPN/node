package domain

type Status struct {
	ID                  string
	State               State
	NodeVersion         string
	OpenVPNVersion      string
	ExecutionID         string
	AppliedConfigSHA256 string
	StartAction         StartAction
}
