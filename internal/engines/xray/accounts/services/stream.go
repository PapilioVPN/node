package services

import (
	"context"
	"errors"
	"io"

	"github.com/PapilioVPN/node/internal/engines/xray/accounts/domain"
)

// SyncUserStream reconciles the named users of one scope after a clean half-close.
func (s *Service) SyncUserStream(ctx context.Context, receive func() (domain.SyncUserRequest, error)) (domain.SyncResult, error) {
	select {
	case s.streams <- struct{}{}:
		defer func() { <-s.streams }()
	default:
		return domain.SyncResult{Outcome: domain.NotApplied, Failure: syncFailure(domain.ErrBusy)}, nil
	}
	var scope domain.Scope
	var tags []string
	accounts := make([]domain.AccountInput, 0)
	for {
		if err := ctx.Err(); err != nil {
			return domain.SyncResult{}, err
		}
		req, err := receive()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return domain.SyncResult{}, err
		}
		if len(accounts) == MaxSyncAccounts {
			return domain.SyncResult{}, domain.ErrInvalid
		}
		if len(accounts) == 0 {
			scope, tags = req.Scope, req.InboundTags
			if _, err := selectInbounds(scope, tags); err != nil {
				return domain.SyncResult{}, err
			}
		} else if req.Scope != scope || !sameTags(tags, req.InboundTags) {
			return domain.SyncResult{}, domain.ErrInvalid
		}
		accounts = append(accounts, accountInput(req))
	}
	if err := ctx.Err(); err != nil {
		return domain.SyncResult{}, err
	}
	if len(accounts) == 0 {
		return domain.SyncResult{}, domain.ErrInvalid
	}
	return s.reconcile(ctx, scope, tags, batchTimeout, accounts, false)
}
