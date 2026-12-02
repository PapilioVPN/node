package services

import (
	"github.com/PapilioVPN/node/internal/engines/xray/accounts/domain"
)

func selectedCredential(a domain.AccountInput) (*domain.Credential, error) {
	switch {
	case !validName(a.Email, 1024):
		return nil, domain.ErrInvalid
	case a.Credential != nil:
		if a.UUID != nil || a.Flow != nil || !validCredential(*a.Credential) {
			return nil, domain.ErrInvalid
		}
		return a.Credential, nil
	case a.UUID != nil:
		c := &domain.Credential{Protocol: domain.VLESS, UUID: *a.UUID, Flow: a.Flow}
		if !validCredential(*c) {
			return nil, domain.ErrInvalid
		}
		return c, nil
	case a.Flow != nil:
		return nil, domain.ErrInvalid
	default:
		return nil, nil
	}
}

func validCredential(c domain.Credential) bool {
	switch c.Protocol {
	case domain.VLESS, domain.VMess:
		_, valid := domain.ParseUUID(c.UUID)
		return valid && c.Password == "" && c.Method == "" && c.Key == "" && c.Auth == "" && c.Peer == nil &&
			(c.Flow == nil || (c.Protocol == domain.VLESS && (*c.Flow == "" || *c.Flow == "xtls-rprx-vision")))
	case domain.Trojan, domain.MASQUE, domain.Shadowsocks:
		return validName(c.Password, 1024) && c.UUID == "" && c.Flow == nil && c.Key == "" && c.Auth == "" && c.Peer == nil &&
			((c.Protocol == domain.Shadowsocks) == (c.Method != ""))
	case domain.SS2022:
		return validName(c.Key, 64) && c.UUID == "" && c.Flow == nil && c.Password == "" && c.Method == "" && c.Auth == "" && c.Peer == nil
	case domain.Hysteria:
		return validName(c.Auth, 1024) && c.UUID == "" && c.Flow == nil && c.Password == "" && c.Method == "" && c.Key == "" && c.Peer == nil
	case domain.WireGuard:
		return c.Peer != nil && c.UUID == "" && c.Flow == nil && c.Password == "" && c.Method == "" && c.Key == "" && c.Auth == ""
	default:
		return false
	}
}
