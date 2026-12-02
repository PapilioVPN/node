package services

import (
	"context"

	"github.com/PapilioVPN/node/internal/engines/openvpn/instances/domain"
)

func (s *Service) Sessions(ctx context.Context, id string) (domain.SessionReport, error) {
	run, err := s.active(id, "")
	if err != nil {
		return domain.SessionReport{}, err
	}
	return run.Sessions(ctx)
}

func (s *Service) Disconnect(ctx context.Context, id, executionID string, sessionID uint64) error {
	if executionID == "" {
		return domain.ErrExecutionChanged
	}
	run, err := s.active(id, executionID)
	if err != nil {
		return err
	}
	return run.Disconnect(ctx, sessionID)
}
