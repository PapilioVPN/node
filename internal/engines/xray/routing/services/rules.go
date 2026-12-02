package services

import (
	"bytes"
	"context"
	"github.com/PapilioVPN/node/internal/engines/xray/routing/domain"
	"time"
)

func (s *Service) AddRoutingRule(ctx context.Context, id string, change domain.RuleChange) error {
	if change.Mode == "" {
		change.Mode = domain.AppendRule
	}
	source := bytes.TrimSpace(change.Source)
	if id == "" || len(source) == 0 || len(change.Source) > 32<<10 || source[0] != '{' ||
		(change.Mode != domain.AppendRule && change.Mode != domain.ReplaceRules) ||
		change.ConfirmReplace != (change.Mode == domain.ReplaceRules) {
		return domain.ErrInvalid
	}
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	return s.controller.AddRoutingRule(ctx, id, source, change.Mode == domain.AppendRule)
}

func (s *Service) RemoveRoutingRule(ctx context.Context, id, tag string) error {
	if id == "" || tag == "" || !validTag(tag) {
		return domain.ErrInvalid
	}
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	return s.controller.RemoveRoutingRule(ctx, id, tag)
}
