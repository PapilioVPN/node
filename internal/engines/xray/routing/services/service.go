package services

import (
	"context"
	"github.com/PapilioVPN/node/internal/engines/xray/routing/domain"
	"sync/atomic"
	"time"
)

type controller interface {
	ListRoutingRules(context.Context, string) ([]domain.Rule, error)
	GetBalancerInfo(context.Context, string, string) (domain.BalancerInfo, error)
	TestRoute(context.Context, string, domain.RouteProbe) (domain.RouteSelection, error)
	OverrideBalancerTarget(context.Context, string, string, string) error
	AddRoutingRule(context.Context, string, []byte, bool) error
	RemoveRoutingRule(context.Context, string, string) error
}

type Service struct {
	controller controller
	probes     atomic.Int32
	lists      atomic.Int32
	balancers  atomic.Int32
}

func New(controller controller) *Service { return &Service{controller: controller} }

// ListRoutingRules returns one ordered native observation, including empty tags.
func (service *Service) ListRoutingRules(ctx context.Context, id string) ([]domain.Rule, error) {
	if id == "" {
		return nil, domain.ErrInvalid
	}
	if err := admit(ctx, &service.lists, 16); err != nil {
		return nil, err
	}
	defer service.lists.Add(-1)
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	return service.controller.ListRoutingRules(ctx, id)
}

// GetBalancerInfo preserves the native override and the strategy's report independently.
func (service *Service) GetBalancerInfo(ctx context.Context, id, tag string) (domain.BalancerInfo, error) {
	if id == "" || tag == "" || !validTag(tag) {
		return domain.BalancerInfo{}, domain.ErrInvalid
	}
	if err := admit(ctx, &service.balancers, 64); err != nil {
		return domain.BalancerInfo{}, err
	}
	defer service.balancers.Add(-1)
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	return service.controller.GetBalancerInfo(ctx, id, tag)
}

func admit(ctx context.Context, active *atomic.Int32, limit int32) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	for count := active.Load(); count < limit; count = active.Load() {
		if active.CompareAndSwap(count, count+1) {
			return nil
		}
	}
	return domain.ErrBusy
}
