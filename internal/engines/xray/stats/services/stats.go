package services

import (
	"context"

	"github.com/PapilioVPN/node/internal/engines/xray/stats/domain"
)

type Source interface {
	Read(context.Context) (domain.Stats, error)
}

type Stats struct {
	source Source
}

func New(source Source) Stats { return Stats{source: source} }

func (s Stats) Get(ctx context.Context) (domain.Stats, error) {
	if s.source == nil {
		return domain.Stats{}, domain.ErrNoBackend
	}
	return s.source.Read(ctx)
}
