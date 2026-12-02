package services

import (
	"context"
	"time"

	interfacesdomain "github.com/PapilioVPN/node/internal/engines/wireguard/interfaces/domain"
	"github.com/PapilioVPN/node/internal/engines/wireguard/peers/domain"
)

type MembershipReader interface {
	ReadMembership(context.Context, string) ([]domain.Member, error)
}

type Membership struct {
	name   string
	reader MembershipReader
}

func NewMembership(name string, reader MembershipReader) *Membership {
	return &Membership{name: name, reader: reader}
}

func (service *Membership) List(ctx context.Context, name string) ([]domain.Member, error) {
	if name == "" || name != service.name {
		return nil, interfacesdomain.ErrNotFound
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return service.reader.ReadMembership(ctx, name)
}
