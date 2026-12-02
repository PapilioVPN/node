package services

import (
	"context"
	"github.com/PapilioVPN/node/internal/engines/xray/routing/domain"
	"time"
)

func (s *Service) TestRoute(ctx context.Context, id string, probe domain.RouteProbe) (domain.RouteSelection, error) {
	if id == "" || !validProbe(probe) {
		return domain.RouteSelection{}, domain.ErrInvalid
	}
	if err := admit(ctx, &s.probes, 16); err != nil {
		return domain.RouteSelection{}, err
	}
	defer s.probes.Add(-1)
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	return s.controller.TestRoute(ctx, id, probe)
}
