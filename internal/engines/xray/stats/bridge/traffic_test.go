package bridge

import (
	"testing"

	"github.com/PapilioVPN/node/internal/engines/xray/stats/domain"
	v1 "github.com/PapilioVPN/node/internal/host/bridge/grpc/proto/v1"
)

func TestTrafficName(t *testing.T) {
	for _, tt := range []struct {
		raw, name string
		direction domain.Direction
	}{
		{"user>>>alice>>>traffic>>>uplink", "alice", domain.Uplink},
		{"user>>>opaque>>>name>>>traffic>>>downlink", "opaque>>>name", domain.Downlink},
		{"inbound>>>shadow-user>>>alice>>>traffic>>>uplink", "", ""},
		{"user>>>alice>>>online", "", ""},
		{"user>>>alice>>>traffic>>>other", "", ""},
	} {
		name, direction, ok := trafficName(tt.raw, "user>>>")
		if name != tt.name || direction != tt.direction || ok != (tt.name != "") {
			t.Errorf("%q => %q %q %v", tt.raw, name, direction, ok)
		}
	}
}

func TestTrafficSelections(t *testing.T) {
	for i, scope := range []domain.Scope{domain.Outbound, domain.Outbound, domain.Inbound, domain.Inbound, domain.User, domain.User} {
		got, err := TrafficRequest(&v1.StatRequest{Type: v1.StatType(i), Name: "opaque>>>name", Reset_: true})
		var name string
		if i%2 == 1 {
			name = "opaque>>>name"
		}
		if err != nil || got != (domain.TrafficRequest{Scope: scope, Name: name, Reset: true}) {
			t.Errorf("selector %d = %+v, %v", i, got, err)
		}
	}
	for _, in := range []*v1.StatRequest{{Type: v1.StatType_UserStat}, {Type: 20}, {Type: v1.StatType_Inbound, Name: "bad\x00tag"}} {
		if _, err := TrafficRequest(in); err == nil {
			t.Errorf("invalid selector passed: %v", in)
		}
	}
}
