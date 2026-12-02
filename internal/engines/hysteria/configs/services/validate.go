package services

import (
	"context"

	"github.com/PapilioVPN/node/internal/engines/hysteria/configs/domain"
	"github.com/PapilioVPN/node/internal/engines/hysteria/configs/preflight"
	"github.com/PapilioVPN/node/internal/engines/hysteria/internal/fault"
)

type Service struct {
	sources map[string]preflight.Source
	slots   chan struct{}
}

func New(sources map[string]preflight.Source) *Service {
	return &Service{sources: sources, slots: make(chan struct{}, 4)}
}

func (s *Service) ValidateConfig(ctx context.Context, req domain.Request) (domain.Result, error) {
	if err := ctx.Err(); err != nil {
		return domain.Result{}, err
	}
	if req.ID == "" {
		return domain.Result{}, fault.ErrInvalid
	}
	source, ok := s.sources[req.ID]
	if !ok {
		return domain.Result{}, fault.ErrNotFound
	}
	select {
	case s.slots <- struct{}{}:
		defer func() { <-s.slots }()
	default:
		return domain.Result{}, fault.ErrBusy
	}
	data, err := source.Read(ctx, req.Source)
	if err != nil {
		return domain.Result{}, err
	}
	_, issue, err := source.Check(ctx, data)
	if err != nil {
		return domain.Result{}, err
	}
	return domain.Result{ID: req.ID, Issue: issue}, nil
}
