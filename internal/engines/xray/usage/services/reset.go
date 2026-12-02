package services

import (
	"context"
	"unicode/utf8"

	"github.com/PapilioVPN/node/internal/engines/xray/usage/domain"
)

// Reset atomically reads and clears one counter. The returned bytes belong to
// the selected counter before the reset acknowledged by Xray.
func (service *Service) Reset(ctx context.Context, counter domain.Counter) (int64, error) {
	if !service.resetEnabled {
		return 0, domain.ErrResetDisabled
	}
	if !validResetName(counter.ID, counter.Scope, counter.Name) ||
		(counter.Direction != domain.Uplink && counter.Direction != domain.Downlink) {
		return 0, domain.ErrInvalid
	}
	return withLimit(ctx, &service.resets, maxConcurrentResets, 1, readTimeout, domain.ErrResetBusy, func(ctx context.Context) (int64, error) {
		return service.counters.Reset(ctx, counter)
	})
}

const maxConcurrentResets = 16

func validResetName(id string, scope domain.Scope, name string) bool {
	return id != "" && scope.Valid() && name != "" && len(name) <= MaxCounterNameBytes && utf8.ValidString(name)
}

// ResetPair returns the outcome of each directional reset on one execution.
func (service *Service) ResetPair(ctx context.Context, pair domain.CounterPair) (domain.PairReset, error) {
	if !service.resetEnabled {
		return domain.PairReset{}, domain.ErrResetDisabled
	}
	if !validResetName(pair.ID, pair.Scope, pair.Name) {
		return domain.PairReset{}, domain.ErrInvalid
	}
	return withLimit(ctx, &service.resets, maxConcurrentResets, 1, readTimeout, domain.ErrResetBusy, func(ctx context.Context) (domain.PairReset, error) {
		return service.counters.ResetPair(ctx, pair)
	})
}
