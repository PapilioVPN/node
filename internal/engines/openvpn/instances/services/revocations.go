package services

import (
	"context"
	"time"

	accessdomain "github.com/PapilioVPN/node/internal/engines/openvpn/access/domain"
	"github.com/PapilioVPN/node/internal/engines/openvpn/instances/domain"
)

func (s *Service) ReadRevocationList(id string) (accessdomain.RevocationStatus, error) {
	if !s.matches(id) {
		return accessdomain.RevocationStatus{}, domain.ErrNotFound
	}
	if s.revocations == nil {
		return accessdomain.RevocationStatus{}, accessdomain.ErrRevocationDisabled
	}
	return s.revocations.Read()
}

func (s *Service) ReplaceRevocationList(ctx context.Context, id string, source []byte) (accessdomain.RevocationStatus, error) {
	work, done, err := s.begin(ctx, id, 4*time.Second)
	if err != nil {
		return accessdomain.RevocationStatus{}, err
	}
	defer done()
	if s.revocations == nil {
		return accessdomain.RevocationStatus{}, accessdomain.ErrRevocationDisabled
	}
	if len(source) > accessdomain.MaxRevocationBytes {
		return accessdomain.RevocationStatus{}, domain.ErrTooLarge
	}
	return s.revocations.Replace(work, source)
}
