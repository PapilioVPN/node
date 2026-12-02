package services

import (
	"context"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/PapilioVPN/node/internal/engines/xray/accounts/domain"
)

type engine interface {
	Edit(context.Context, string, []string, func(EditSession) error) error
	Add(context.Context, domain.Scope, domain.Account) error
	Remove(context.Context, domain.Scope, string) error
	Count(context.Context, domain.Scope) (int64, error)
}

type Service struct {
	engine  engine
	slots   chan struct{}
	streams chan struct{}
}

func New(engine engine) *Service {
	return &Service{engine: engine, slots: make(chan struct{}, 32), streams: make(chan struct{}, 8)}
}

func (s *Service) Add(ctx context.Context, req domain.AddRequest) error {
	id, valid := domain.ParseUUID(req.UUID)
	if !valid || !validName(req.Email, 1024) {
		return domain.ErrInvalid
	}
	ctx, done, err := s.begin(ctx, req.Scope)
	if err != nil {
		return err
	}
	defer done()
	return s.engine.Add(ctx, req.Scope, domain.Account{Email: req.Email, ID: id})
}

func (s *Service) Remove(ctx context.Context, req domain.RemoveRequest) error {
	if !validName(req.Email, 1024) {
		return domain.ErrInvalid
	}
	ctx, done, err := s.begin(ctx, req.Scope)
	if err != nil {
		return err
	}
	defer done()
	return s.engine.Remove(ctx, req.Scope, req.Email)
}

func (s *Service) Count(ctx context.Context, scope domain.Scope) (int64, error) {
	ctx, done, err := s.begin(ctx, scope)
	if err != nil {
		return 0, err
	}
	defer done()
	return s.engine.Count(ctx, scope)
}

func (s *Service) begin(ctx context.Context, scope domain.Scope) (context.Context, func(), error) {
	return s.beginWithin(ctx, scope, time.Second)
}

func (s *Service) beginWithin(ctx context.Context, scope domain.Scope, timeout time.Duration) (context.Context, func(), error) {
	if !validScope(scope) {
		return nil, nil, domain.ErrInvalid
	}
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	select {
	case s.slots <- struct{}{}:
	default:
		return nil, nil, domain.ErrBusy
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	return ctx, func() {
		cancel()
		<-s.slots
	}, nil
}

func validScope(scope domain.Scope) bool {
	return validName(scope.InstanceID, 63) && validName(scope.InboundTag, 1024)
}

func validName(value string, maxBytes int) bool {
	return len(value) > 0 && len(value) <= maxBytes && utf8.ValidString(value) &&
		strings.IndexFunc(value, unicode.IsControl) == -1
}
