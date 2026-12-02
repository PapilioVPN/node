package services

import (
	"context"

	accessdomain "github.com/PapilioVPN/node/internal/engines/openvpn/access/domain"
	"github.com/PapilioVPN/node/internal/engines/openvpn/instances/domain"
)

// Driver validates source syntax and launches an execution through confirmed readiness.
type Driver interface {
	Check(context.Context, []byte) (domain.Issue, error)
	Start(context.Context, []byte) (domain.Execution, error)
}

type Revocations interface {
	Read() (accessdomain.RevocationStatus, error)
	Replace(context.Context, []byte) (accessdomain.RevocationStatus, error)
}
