package domain

import (
	"time"
)

type Checkpoint struct {
	Link           Link          `json:"link"`
	SHA256         string        `json:"applied_config_sha256,omitempty"`
	MTU            uint32        `json:"mtu,omitempty"`
	Fixed          FixedConfig   `json:"fixed"`
	StartedAt      time.Time     `json:"started_at,omitzero"`
	LeaseExpiresAt time.Time     `json:"-"`
	LeaseWindow    time.Duration `json:"-"`
}

func (checkpoint Checkpoint) Matches(link Interface) bool {
	return link.Up && checkpoint.MTU == link.MTU && checkpoint.Owns(link)
}

func (checkpoint Checkpoint) Owns(link Interface) bool {
	return checkpoint.Link.Name == link.Name &&
		checkpoint.Link.Index == link.Index && checkpoint.Link.Alias == link.Alias
}
