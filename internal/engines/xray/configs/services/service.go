package services

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/PapilioVPN/node/internal/engines/xray/configs/domain"
	"github.com/PapilioVPN/node/internal/engines/xray/configs/runconfig"
)

type Service struct {
	config     domain.Config
	validating atomic.Bool
	run        func(context.Context, domain.Config) (*domain.Issue, error)
}

func New(config domain.Config) *Service {
	return &Service{config: config, run: runNative}
}

func (service *Service) Validate(ctx context.Context, req domain.Request) (domain.Result, error) {
	if req.ID == "" || req.ID != service.config.ID {
		return domain.Result{}, domain.ErrNotFound
	}
	if err := ctx.Err(); err != nil {
		return domain.Result{}, err
	}
	if len(req.ConfigJSON) > runconfig.MaxSourceBytes {
		return domain.Result{}, runconfig.ErrSourceTooLarge
	}
	if !service.validating.CompareAndSwap(false, true) {
		return domain.Result{}, domain.ErrBusy
	}
	defer service.validating.Store(false)

	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	var issue *domain.Issue
	var err error
	if req.ConfigJSON == nil {
		issue, err = service.run(ctx, service.config)
	} else {
		if !runconfig.ValidJSONSource(req.ConfigJSON) {
			return domain.Result{ID: req.ID, Issue: &domain.Issue{Code: domain.DecodeError}}, nil
		}
		issue, err = CheckSource(ctx, service.config.Executable, service.config.RuntimeDirectory, req.ConfigJSON)
	}
	if err != nil {
		return domain.Result{}, fmt.Errorf("%w: %w", domain.ErrFailed, err)
	}
	return domain.Result{ID: req.ID, Issue: issue}, nil
}
