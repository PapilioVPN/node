package services

import (
	"context"
	"time"
	"unicode/utf8"

	"github.com/PapilioVPN/node/internal/engines/xray/outbounds/domain"
)

type reader interface {
	Read(context.Context, string) ([]domain.Observation, error)
}

type Service struct {
	reader reader
	active chan struct{}
}

func New(reader reader) *Service {
	return &Service{reader: reader, active: make(chan struct{}, 32)}
}

// Get returns the recorded snapshot or a single exact tag from it.
func (service *Service) Get(ctx context.Context, request domain.Request) ([]domain.Observation, error) {
	if request.InstanceID == "" || (request.Tag != nil &&
		(*request.Tag == "" || len(*request.Tag) > 4096 || !utf8.ValidString(*request.Tag))) {
		return nil, domain.ErrInvalid
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	select {
	case service.active <- struct{}{}:
		defer func() { <-service.active }()
	default:
		return nil, domain.ErrBusy
	}
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	samples, err := service.reader.Read(ctx, request.InstanceID)
	if err != nil || request.Tag == nil {
		return samples, err
	}
	for i := range samples {
		if samples[i].Tag == *request.Tag {
			return samples[i : i+1 : i+1], nil
		}
	}
	return []domain.Observation{{Tag: *request.Tag, Status: domain.NoSample}}, nil
}
