package services

import (
	"context"
	"errors"

	"github.com/PapilioVPN/node/internal/engines/openvpn/instances/domain"
)

func (s *Service) FollowLogs(ctx context.Context, id, executionID string, after uint64, send func(domain.LogBatch) error) error {
	run, err := s.active(id, executionID)
	if err != nil {
		return err
	}
	if after != 0 && executionID == "" {
		return domain.ErrExecutionChanged
	}
	select {
	case s.logReaders <- struct{}{}:
		defer func() { <-s.logReaders }()
	default:
		return domain.ErrBusy
	}
	for {
		batch, err := run.Logs(ctx, after)
		if errors.Is(err, domain.ErrNotReady) {
			return nil
		}
		if err != nil {
			return err
		}
		if err := send(batch); err != nil {
			return err
		}
		after = batch.Entries[len(batch.Entries)-1].Sequence
	}
}
