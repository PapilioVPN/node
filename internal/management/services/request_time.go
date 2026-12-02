package services

import (
	"github.com/PapilioVPN/node/internal/settings"
	"github.com/PapilioVPN/node/internal/shared/utils"
)

// NewRequestTracker enables last-seen tracking only on authenticated TLS listeners.
func NewRequestTracker(config settings.Management) *utils.LastSeen {
	if !config.RenewLeaseOnAuthRequest || config.TLS.CertFile == "" ||
		(config.APIKey == "" && config.TLS.ClientCAFile == "") {
		return nil
	}
	return utils.NewLastSeen()
}
