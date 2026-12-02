package services

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/PapilioVPN/node/internal/engines/xray/stats/domain"
	"golang.org/x/sync/errgroup"
)

const resetTimeout = 3 * time.Second

type Counters interface {
	Traffic(context.Context, domain.TrafficRequest) ([]domain.Counter, error)
	Clear(context.Context, domain.Scope, domain.Counter) (int64, bool, error)
}

type Traffic struct {
	source Counters
	reset  atomic.Bool
}

func NewTraffic(source Counters) *Traffic { return &Traffic{source: source} }

func (s *Traffic) Get(ctx context.Context, req domain.TrafficRequest) ([]domain.Counter, error) {
	if s.source == nil {
		return nil, domain.ErrNoBackend
	}
	if !req.Reset {
		return s.source.Traffic(ctx, req)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !s.reset.CompareAndSwap(false, true) {
		return nil, domain.ErrResetBusy
	}
	defer s.reset.Store(false)

	ctx, cancel := context.WithTimeout(ctx, resetTimeout)
	defer cancel()
	if req.Name == "" {
		return s.source.Traffic(ctx, req)
	}
	return s.clearNamed(ctx, req.Scope, req.Name)
}

func (s *Traffic) clearNamed(ctx context.Context, scope domain.Scope, name string) ([]domain.Counter, error) {
	targets := []domain.Counter{{Name: name, Direction: domain.Uplink}, {Name: name, Direction: domain.Downlink}}
	group, run := errgroup.WithContext(ctx)
	for i := range targets {
		group.Go(func() error {
			if err := run.Err(); err != nil {
				return err
			}
			value, present, err := s.source.Clear(run, scope, targets[i])
			if err != nil {
				return err
			}
			if !present {
				targets[i].Name = ""
			}
			targets[i].Bytes = value
			return nil
		})
	}
	if err := group.Wait(); err != nil {
		return nil, fmt.Errorf("%w: %w", domain.ErrResetIncomplete, err)
	}
	out := targets[:0]
	for _, target := range targets {
		if target.Name != "" {
			out = append(out, target)
		}
	}
	return out, nil
}
