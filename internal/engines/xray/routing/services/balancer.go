package services

import (
	"context"
	"github.com/PapilioVPN/node/internal/engines/xray/routing/domain"
	"time"
)

func (s *Service) OverrideBalancerTarget(ctx context.Context, id, tag string, target *string) error {
	if id == "" || tag == "" || !validTag(tag) || target == nil || !validTag(*target) {
		return domain.ErrInvalid
	}
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	return s.controller.OverrideBalancerTarget(ctx, id, tag, *target)
}
