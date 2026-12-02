package services

import (
	"context"
	"time"

	"github.com/PapilioVPN/node/internal/engines/hysteria/stats/domain"
)

type Native interface {
	Traffic(context.Context, bool) (map[string]domain.Counter, error)
	Online(context.Context) (map[string]uint64, error)
	Kick(context.Context, []string) error
}

type Execution struct {
	Number   uint64
	ReadyAt  time.Time
	Lifetime context.Context
	Native   Native
}
