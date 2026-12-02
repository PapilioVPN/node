package services

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/PapilioVPN/node/internal/engines/xray/stats/domain"
	"golang.org/x/sync/errgroup"
)

const (
	resetTimeout = 3 * time.Second
	resetLimit   = 1024
	resetWorkers = 8
)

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
	if req.Name != "" {
		targets := []domain.Counter{{Name: req.Name, Direction: domain.Uplink}, {Name: req.Name, Direction: domain.Downlink}}
		return s.clear(ctx, req.Scope, targets, []int{0, 1})
	}

	// Native matching is by substring and resets before responding, so
	// discovery must be read-only and writes must use exact keys.
	req.Reset = false
	targets, err := s.source.Traffic(ctx, req)
	if err != nil {
		return nil, err
	}
	if len(targets) > resetLimit {
		return nil, domain.ErrResetLimit
	}
	type key struct {
		name      string
		direction domain.Direction
	}
	seen := make(map[key]struct{}, len(targets))
	var pending []int
	for i, target := range targets {
		id := key{target.Name, target.Direction}
		if _, found := seen[id]; found || target.Name == "" || (target.Direction != domain.Uplink && target.Direction != domain.Downlink) {
			return nil, domain.ErrResetTargets
		}
		seen[id] = struct{}{}
		// At an atomic zero observation, a swap to zero would have no
		// effect. Keep that zero and leave any later increments intact.
		if target.Bytes != 0 {
			pending = append(pending, i)
		}
	}
	return s.clear(ctx, req.Scope, targets, pending)
}

func (s *Traffic) clear(ctx context.Context, scope domain.Scope, targets []domain.Counter, pending []int) ([]domain.Counter, error) {
	if len(pending) == 0 {
		return targets, nil
	}
	group, run := errgroup.WithContext(ctx)
	group.SetLimit(resetWorkers)
	admitted := 0
	for _, i := range pending {
		if run.Err() != nil {
			break
		}
		admitted++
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
	// Wait cancels run even on success. Use the parent deadline to detect an
	// interrupted schedule without inventing a failed completed swap.
	if err := group.Wait(); err != nil {
		return nil, fmt.Errorf("%w: %w", domain.ErrResetIncomplete, err)
	}
	if admitted != len(pending) {
		return nil, fmt.Errorf("%w: %w", domain.ErrResetIncomplete, ctx.Err())
	}
	out := targets[:0]
	for _, target := range targets {
		if target.Name != "" {
			out = append(out, target)
		}
	}
	return out, nil
}
