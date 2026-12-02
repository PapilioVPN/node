// Package stats owns Xray runtime statistics.
package stats

import (
	"github.com/PapilioVPN/node/internal/engines/xray/stats/bridge"
	"github.com/PapilioVPN/node/internal/engines/xray/stats/services"
)

// New wires the stats operation to the existing engine connection.
func New(client *bridge.Client) services.Stats {
	if client == nil {
		return services.New(nil)
	}
	return services.New(client)
}

func NewTraffic(client *bridge.Client) *services.Traffic {
	if client == nil {
		return services.NewTraffic(nil)
	}
	return services.NewTraffic(client)
}
