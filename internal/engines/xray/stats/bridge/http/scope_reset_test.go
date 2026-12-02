package http

import (
	"fmt"
	"testing"

	"github.com/PapilioVPN/node/internal/engines/xray/usage/domain"
)

func TestScopeReportJSON(t *testing.T) {
	report := []domain.CounterReset{
		{Name: "team>>>café\"\n", Direction: domain.Uplink, DirectionReset: domain.DirectionReset{
			Effect: domain.ResetAcknowledged, PreviousBytes: -42,
		}},
		{Name: "alice", Direction: domain.Downlink, DirectionReset: domain.DirectionReset{Effect: domain.ResetUnknown}},
	}
	want := `{"outcome":"unknown","counters":[{"name":"team\u003e\u003e\u003ecafé\"\n","direction":"uplink","result":{"effect":"acknowledged","previous_bytes":-42}},{"name":"alice","direction":"downlink","result":{"effect":"unknown"}}]}` + "\n"
	if got := string(appendScopeReport("unknown", report)); got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
	if got := string(appendScopeReport("complete", nil)); got != "{\"outcome\":\"complete\",\"counters\":[]}\n" {
		t.Fatalf("empty report: %s", got)
	}
}

func BenchmarkScopeReportJSON(b *testing.B) {
	report := make([]domain.CounterReset, 1000)
	for i := range report {
		row := &report[i]
		row.Name = fmt.Sprintf("account-%04d", i/2)
		row.Direction = domain.Uplink
		if i%2 != 0 {
			row.Direction = domain.Downlink
		}
		row.Effect = domain.ResetAcknowledged
	}
	b.ReportAllocs()
	for b.Loop() {
		if body := appendScopeReport("complete", report); len(body) != 100036 {
			b.Fatalf("unexpected report size %d", len(body))
		}
	}
}
