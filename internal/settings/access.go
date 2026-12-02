package settings

import (
	"errors"
	"fmt"

	"github.com/PapilioVPN/node/internal/access"
)

type accessFile struct {
	Controllers []controllerFile `yaml:"controllers"`
}

type controllerFile struct {
	ID    string             `yaml:"id"`
	Allow []access.Operation `yaml:"allow"`
}

func (f *accessFile) policy(tlsEnabled bool) (access.Policy, error) {
	if f == nil {
		return access.Policy{}, nil
	}
	if !tlsEnabled {
		return access.Policy{}, errors.New("access requires tls")
	}
	grants := make([]access.Grant, 0, len(f.Controllers))
	for i, controller := range f.Controllers {
		id, err := access.ParseIdentity(controller.ID)
		if err != nil {
			return access.Policy{}, fmt.Errorf("access controller %d: %w", i+1, err)
		}
		grants = append(grants, access.Grant{ID: id, Allow: controller.Allow})
	}
	policy, err := access.New(grants)
	if err != nil {
		return access.Policy{}, fmt.Errorf("access: %w", err)
	}
	return policy, nil
}
