package services

import (
	"context"
	"encoding/base64"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/PapilioVPN/node/internal/engines/wireguard/interfaces/domain"
)

func TestConfigInitialPeers(t *testing.T) {
	key := [32]byte{2}
	source := []byte(`{"private_key":"AQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQE=","addresses":["192.0.2.1/24"],"initial_peers":[{"public_key":"` + base64.StdEncoding.EncodeToString(key[:]) + `","allowed_ips":["192.0.2.2/32"]}]}`)
	config, err := parseConfig(source)
	if err != nil {
		t.Fatal(err)
	}
	if len(config.InitialPeers) != 1 || config.InitialPeers[0].PublicKey != key {
		t.Fatalf("initial peers = %+v", config.InitialPeers)
	}
}

const validSource = `{"private_key":"AQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQE=","addresses":["192.0.2.1/24"]}`

func TestConfigValidation(t *testing.T) {
	for _, tc := range []struct {
		name   string
		source string
		issue  domain.ConfigIssue
	}{
		{"valid", validSource, domain.ConfigIssueNone},
		{"empty", "", domain.ConfigIssueInvalidJSON},
		{"null", "null", domain.ConfigIssueInvalidJSON},
		{"non-JSON whitespace", validSource + "\u00a0", domain.ConfigIssueInvalidJSON},
		{"trailing JSON", validSource + "{}", domain.ConfigIssueInvalidJSON},
		{"unknown field", strings.TrimSuffix(validSource, "}") + `,"secret":"private-value"}`, domain.ConfigIssueInvalidJSON},
		{"invalid key encoding", `{"private_key":"invalid-key!"}`, domain.ConfigIssueInvalidPrivateKey},
		{"zero key", `{"private_key":"AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="}`, domain.ConfigIssueInvalidPrivateKey},
		{"missing addresses", strings.Replace(validSource, `["192.0.2.1/24"]`, "[]", 1), domain.ConfigIssueInvalidAddresses},
		{"invalid prefix", strings.Replace(validSource, "/24", "/0", 1), domain.ConfigIssueInvalidAddresses},
		{"duplicate address", strings.Replace(validSource, `"192.0.2.1/24"`, `"192.0.2.1/24","192.0.2.1/32"`, 1), domain.ConfigIssueDuplicateAddress},
		{"MTU", strings.TrimSuffix(validSource, "}") + `,"mtu":-1}`, domain.ConfigIssueInvalidMTU},
		{"IPv6 MTU", strings.Replace(strings.TrimSuffix(validSource, "}"), "192.0.2.1/24", "fd00::1/64", 1) + `,"mtu":1279}`, domain.ConfigIssueInvalidMTU},
		{"port", strings.TrimSuffix(validSource, "}") + `,"listen_port":65536}`, domain.ConfigIssueInvalidListenPort},
		{"maximum size", validSource + strings.Repeat(" ", MaxConfigBytes-len(validSource)), domain.ConfigIssueNone},
	} {
		t.Run(tc.name, func(t *testing.T) {
			validator := NewValidator("wg0")
			issue, err := validator.Check(t.Context(), "wg0", []byte(tc.source))
			if err != nil || issue != tc.issue {
				t.Fatalf("Check returned %d, %v, want %d", issue, err, tc.issue)
			}
			_, err = parseConfig([]byte(tc.source))
			if tc.issue != domain.ConfigIssueNone && (!errors.Is(err, domain.ErrInvalid) || !errors.Is(err, tc.issue)) {
				t.Fatalf("Start parser returned %v, want %v", err, tc.issue)
			}
		})
	}
}

func TestConfigValidationAdmission(t *testing.T) {
	validator := NewValidator("wg0")
	ctx, cancel := context.WithDeadline(t.Context(), time.Time{})
	defer cancel()
	if _, err := validator.Check(ctx, "wg0", []byte(validSource)); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expired validation = %v", err)
	}
	validator.mu.Lock()
	defer validator.mu.Unlock()
	if _, err := validator.Check(t.Context(), "wg0", []byte(validSource)); !errors.Is(err, domain.ErrBusy) {
		t.Fatalf("overlapping validation = %v", err)
	}
}

func FuzzConfigValidation(f *testing.F) {
	f.Add([]byte(validSource))
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, source []byte) {
		if len(source) > MaxConfigBytes {
			t.Skip()
		}
		validator := NewValidator("wg0")
		issue, err := validator.Check(t.Context(), "wg0", source)
		if err != nil {
			t.Fatal(err)
		}
		_, err = parseConfig(source)
		if issue == domain.ConfigIssueNone && err != nil || issue != domain.ConfigIssueNone && !errors.Is(err, issue) {
			t.Fatalf("validator and Start parser differed, issue %v, parse error %v", issue, err)
		}
	})
}
