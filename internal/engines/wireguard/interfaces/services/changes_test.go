package services

import (
	"testing"

	"github.com/PapilioVPN/node/internal/engines/wireguard/interfaces/domain"
)

func TestLiveFieldsIncludesCombinedChanges(t *testing.T) {
	before, err := parseConfig([]byte(`{"private_key":"AQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQE=","addresses":["192.0.2.1/24"],"mtu":1400,"listen_port":51820}`))
	if err != nil {
		t.Fatal(err)
	}
	after := before
	after.MTU = 1300
	after.ListenPort = 51821
	checkpoint := domain.Checkpoint{MTU: before.MTU, Fixed: before.Fixed()}
	if got := checkpoint.LiveField(after); got != domain.LiveMTU|domain.LivePort {
		t.Fatalf("combined MTU and port change classified as %v", got)
	}
}
