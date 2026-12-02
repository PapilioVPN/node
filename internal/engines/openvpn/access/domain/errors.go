package domain

import "errors"

var (
	ErrRevocationDisabled    = errors.New("managed OpenVPN revocations are disabled")
	ErrRevocationRejected    = errors.New("OpenVPN revocation list was rejected")
	ErrRevocationUnavailable = errors.New("OpenVPN revocation list is unavailable")
)
