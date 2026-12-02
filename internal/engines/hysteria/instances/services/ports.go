package services

import (
	"context"
	"time"

	logs "github.com/PapilioVPN/node/internal/engines/hysteria/logs/services"
	stats "github.com/PapilioVPN/node/internal/engines/hysteria/stats/services"
)

type Backend interface {
	Source(context.Context, []byte) ([]byte, error)
	Prepare(context.Context, []byte) (Candidate, error)
}

type Candidate interface {
	Launch(context.Context, uint64) (Run, error)
}

type Run interface {
	Version() string
	Context() context.Context
	Stats() stats.Native
	Logs() *logs.Journal
	Done() <-chan struct{}
	Stop(context.Context)
}

type Execution struct {
	Number  uint64
	ReadyAt time.Time
	Run     Run
}
