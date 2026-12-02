package main

import (
	"errors"
	"fmt"

	"github.com/PapilioVPN/node/internal/server"
)

type accessFile struct {
	Controllers []controllerFile `yaml:"controllers"`
}

type controllerFile struct {
	ID    string             `yaml:"id"`
	Allow []server.Operation `yaml:"allow"`
}

func (f *accessFile) policy(tlsEnabled bool) (server.Policy, error) {
	if f == nil {
		return server.Policy{}, nil
	}
	if !tlsEnabled {
		return server.Policy{}, errors.New("access requires tls")
	}
	grants := make([]server.Grant, 0, len(f.Controllers))
	for i, controller := range f.Controllers {
		id, err := server.ParseIdentity(controller.ID)
		if err != nil {
			return server.Policy{}, fmt.Errorf("access controller %d: %w", i+1, err)
		}
		grants = append(grants, server.Grant{ID: id, Allow: controller.Allow})
	}
	policy, err := server.New(grants)
	if err != nil {
		return server.Policy{}, fmt.Errorf("access: %w", err)
	}
	return policy, nil
}
