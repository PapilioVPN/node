package domain

type IssueCode string

const (
	DecodeError    IssueCode = "config_decode_error"
	ConfigRejected IssueCode = "config_rejected"
)
