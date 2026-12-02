package services

import (
	"context"
	"errors"
	"io"
	"os"
	"syscall"
	"time"

	"github.com/PapilioVPN/node/internal/engines/openvpn/instances/domain"
)

func (s *Service) Validate(ctx context.Context, id string, proposed []byte) (domain.Validation, error) {
	ctx, done, err := s.begin(ctx, id, 4*time.Second)
	if err != nil {
		return domain.Validation{}, err
	}
	defer done()
	source, err := s.source(proposed)
	if err != nil {
		return domain.Validation{}, err
	}
	issue, err := s.driver.Check(ctx, source)
	return domain.Validation{ID: id, Issue: issue}, err
}

func (s *Service) source(proposed []byte) ([]byte, error) {
	if proposed == nil {
		file, err := os.OpenFile(s.configFile, os.O_RDONLY|syscall.O_NONBLOCK, 0)
		if err != nil {
			return nil, errors.Join(domain.ErrSourceUnavailable, err)
		}
		defer file.Close()
		stat, err := file.Stat()
		if err != nil || !stat.Mode().IsRegular() {
			return nil, errors.Join(domain.ErrSourceUnavailable, err)
		}
		proposed, err = io.ReadAll(io.LimitReader(file, domain.MaxSourceBytes+1))
		if err != nil {
			return nil, errors.Join(domain.ErrSourceUnavailable, err)
		}
	}
	if len(proposed) > domain.MaxSourceBytes {
		return nil, domain.ErrTooLarge
	}
	return proposed, nil
}
