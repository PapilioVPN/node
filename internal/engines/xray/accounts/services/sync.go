package services

import (
	"context"
	"errors"
	"iter"
	"time"

	"github.com/PapilioVPN/node/internal/engines/xray/accounts/domain"
)

// EditSession stages accepted membership across all selected inbounds.
type EditSession interface {
	// Inbounds follows the requested tag order. An excluded tag has a nil editor.
	Inbounds() []Editor
	CheckStaged() error
}

// Editor is valid only inside Engine.Edit. Its mutations share one execution
// and reuse the same native effects and acknowledgement fence as Add/Remove.
type Editor interface {
	Name(email string) (string, error)
	Named() iter.Seq2[string, domain.Key]
	Capacity() int
	Lookup(name string) (domain.Key, bool)
	HasID(domain.IDKey) bool
	Prepare(email string, credential domain.Credential) (domain.PreparedAccount, error)
	Stage(full bool, members []domain.PlannedMember, removals []string, additions []domain.PreparedAccount) error
	Add(domain.PreparedAccount) error
	Remove(name string) error
}

func accountInput(req domain.SyncUserRequest) domain.AccountInput {
	return domain.AccountInput{
		Email: req.Email, UUID: req.UUID, Flow: req.Flow, Credential: req.Credential, Assignments: req.Assignments,
	}
}

func (s *Service) SyncUser(ctx context.Context, req domain.SyncUserRequest) (domain.SyncResult, error) {
	return s.reconcile(ctx, req.Scope, req.InboundTags, time.Second, []domain.AccountInput{accountInput(req)}, false)
}

func (s *Service) reconcile(ctx context.Context, scope domain.Scope, tags []string, timeout time.Duration, accounts []domain.AccountInput, full bool) (domain.SyncResult, error) {
	selected, err := selectInbounds(scope, tags)
	if err != nil {
		return domain.SyncResult{}, err
	}
	groups, err := selected.changes(accounts, full)
	if err != nil {
		return domain.SyncResult{}, err
	}

	var result domain.SyncResult
	ctx, done, err := s.beginWithin(ctx, domain.Scope{InstanceID: selected.instanceID, InboundTag: selected.tags[0]}, timeout)
	if err == nil {
		defer done()
		err = s.engine.Edit(ctx, selected.instanceID, selected.tags, func(session EditSession) error {
			return applyPlans(session, groups, full, &result)
		})
	}
	if errors.Is(err, domain.ErrInvalid) {
		return domain.SyncResult{}, err
	}
	switch {
	case err == nil:
		result.Outcome = domain.Confirmed
	case errors.Is(err, domain.ErrUnknownEffect), errors.Is(err, domain.ErrRecoveryCommitUnknown):
		result.Outcome = domain.Unknown
	case result.Added+result.Removed > 0:
		result.Outcome = domain.Partial
	default:
		result.Outcome = domain.NotApplied
	}
	if err != nil {
		result.Failure = syncFailure(err)
	}
	return result, nil
}

func addAccount(r *domain.SyncResult, editor Editor, account domain.PreparedAccount) error {
	if err := editor.Add(account); err != nil {
		return err
	}
	r.Added++
	return nil
}

func removeAccount(r *domain.SyncResult, editor Editor, email string) error {
	if err := editor.Remove(email); err != nil {
		return err
	}
	r.Removed++
	return nil
}

func syncFailure(err error) string {
	switch {
	case errors.Is(err, context.Canceled):
		return "canceled"
	case errors.Is(err, context.DeadlineExceeded):
		return "deadline"
	case errors.Is(err, domain.ErrInstanceMissing):
		return "instance_missing"
	case errors.Is(err, domain.ErrInboundMissing):
		return "inbound_missing"
	case errors.Is(err, domain.ErrProtocol):
		return "wrong_protocol"
	case errors.Is(err, domain.ErrAmbiguous):
		return "ambiguous"
	case errors.Is(err, domain.ErrExists):
		return "conflict"
	case errors.Is(err, domain.ErrBusy):
		return "busy"
	case errors.Is(err, domain.ErrFenced):
		return "fenced"
	case errors.Is(err, domain.ErrTooLarge):
		return "capacity"
	case errors.Is(err, domain.ErrUnknownEffect):
		return "native_acknowledgement_unknown"
	case errors.Is(err, domain.ErrRecoveryWrite):
		return "recovery_write_failed"
	case errors.Is(err, domain.ErrRecoveryCommitUnknown):
		return "recovery_commit_unknown"
	default:
		return "unavailable"
	}
}
