package domain

import "context"

type Execution interface {
	Done() <-chan struct{}
	Version() string
	ExecutionID() string
	Sessions(context.Context) (SessionReport, error)
	Disconnect(context.Context, uint64) error
	Logs(context.Context, uint64) (LogBatch, error)
	Stop(context.Context) error
}
