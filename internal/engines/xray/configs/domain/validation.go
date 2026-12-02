package domain

type Issue struct {
	Code   IssueCode
	Line   uint32
	Column uint32
}

type Request struct {
	ID         string
	ConfigJSON []byte // nil selects the configured file.
}

type Result struct {
	ID    string
	Issue *Issue
}
