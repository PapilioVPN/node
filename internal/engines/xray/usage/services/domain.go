package services

import (
	"strings"

	"github.com/PapilioVPN/node/internal/engines/xray/usage/domain"
)

// SplitCounter separates the direction suffix from a key without its scope prefix.
func SplitCounter(key string) (string, domain.Direction) {
	if name, ok := strings.CutSuffix(key, ">>>traffic>>>uplink"); ok {
		return name, domain.Uplink
	}
	if name, ok := strings.CutSuffix(key, ">>>traffic>>>downlink"); ok {
		return name, domain.Downlink
	}
	return "", ""
}
