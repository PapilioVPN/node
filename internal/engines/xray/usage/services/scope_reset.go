package services

import (
	"context"
	"time"

	"github.com/PapilioVPN/node/internal/engines/xray/usage/domain"
)

const scopeResetTimeout = 5 * time.Second

// ResetScope returns an ordered result for each selected counter. A nil
// report with an error means no per-counter effects could be reported.
func (service *Service) ResetScope(ctx context.Context, request domain.ScopeReset) ([]domain.CounterReset, error) {
	if !service.resetEnabled {
		return nil, domain.ErrResetDisabled
	}
	if request.ID == "" || !request.Scope.Valid() || request.MaxCounters == 0 || request.MaxCounters > domain.MaxScopeResetCounters {
		return nil, domain.ErrInvalid
	}
	weight := min(service.scopeConcurrency, int32(request.MaxCounters))
	return withLimit(ctx, &service.resets, maxConcurrentResets, weight, scopeResetTimeout, domain.ErrResetBusy, func(ctx context.Context) ([]domain.CounterReset, error) {
		return service.counters.ResetScope(ctx, request, int(weight))
	})
}
