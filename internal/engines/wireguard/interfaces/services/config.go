package services

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/netip"
	"sync"

	"github.com/PapilioVPN/node/internal/engines/wireguard/interfaces/domain"
	peersdomain "github.com/PapilioVPN/node/internal/engines/wireguard/peers/domain"
	peers "github.com/PapilioVPN/node/internal/engines/wireguard/peers/services"
)

const MaxConfigBytes = 1 << 20

type Validator struct {
	name string
	mu   sync.Mutex
}

func NewValidator(name string) *Validator {
	return &Validator{name: name}
}

func (v *Validator) Check(ctx context.Context, name string, source []byte) (domain.ConfigIssue, error) {
	if name == "" || name != v.name {
		return domain.ConfigIssueNone, domain.ErrNotFound
	}
	if len(source) > MaxConfigBytes {
		return domain.ConfigIssueNone, domain.ErrTooLarge
	}
	if err := ctx.Err(); err != nil {
		return domain.ConfigIssueNone, err
	}
	if !v.mu.TryLock() {
		return domain.ConfigIssueNone, domain.ErrBusy
	}
	defer v.mu.Unlock()
	_, err := parseConfig(source)
	if canceled := ctx.Err(); canceled != nil {
		return domain.ConfigIssueNone, canceled
	}
	var issue domain.ConfigIssue
	if errors.As(err, &issue) {
		return issue, nil
	}
	return domain.ConfigIssueNone, err
}

func parseConfig(source []byte) (domain.Config, error) {
	return parseConfigWithPeerKey(source, [32]byte{})
}

func parseConfigWithPeerKey(source []byte, defaultKey [32]byte) (domain.Config, error) {
	if len(source) > MaxConfigBytes {
		return domain.Config{}, domain.ErrTooLarge
	}
	source = bytes.Trim(source, " \t\r\n")
	if len(source) == 0 || source[0] != '{' {
		return domain.Config{}, domain.ConfigIssueInvalidJSON
	}
	var input struct {
		PrivateKey   []byte          `json:"private_key"`
		Addresses    []string        `json:"addresses"`
		ListenPort   uint16          `json:"listen_port"`
		MTU          uint32          `json:"mtu"`
		InitialPeers json.RawMessage `json:"initial_peers"`
	}
	decoder := json.NewDecoder(bytes.NewReader(source))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		return domain.Config{}, decodeIssue(err)
	}
	if decoder.Decode(new(json.RawMessage)) != io.EOF {
		return domain.Config{}, domain.ConfigIssueInvalidJSON
	}
	if len(input.PrivateKey) != 32 || [32]byte(input.PrivateKey) == [32]byte{} {
		return domain.Config{}, domain.ConfigIssueInvalidPrivateKey
	}
	if len(input.Addresses) == 0 || len(input.Addresses) > 16 {
		return domain.Config{}, domain.ConfigIssueInvalidAddresses
	}
	if input.MTU == 0 {
		input.MTU = 1420
	}
	if input.MTU < 576 || input.MTU > 9000 {
		return domain.Config{}, domain.ConfigIssueInvalidMTU
	}
	config := domain.Config{
		PrivateKey: [32]byte(input.PrivateKey), ListenPort: input.ListenPort, MTU: input.MTU,
		Addresses: make([]netip.Prefix, 0, len(input.Addresses)),
	}
	if len(input.InitialPeers) != 0 {
		var initial []peersdomain.Input
		peerDecoder := json.NewDecoder(bytes.NewReader(input.InitialPeers))
		peerDecoder.DisallowUnknownFields()
		if err := peerDecoder.Decode(&initial); err != nil || initial == nil {
			return domain.Config{}, domain.ConfigIssueInvalidInitialPeers
		}
		prepared, err := peers.Prepare(withDefaultPeerKeys(initial, &defaultKey))
		if err != nil {
			return domain.Config{}, domain.ConfigIssueInvalidInitialPeers
		}
		if len(prepared) != 0 {
			public := config.PublicKey()
			for _, peer := range prepared {
				if peer.PublicKey == public {
					return domain.Config{}, domain.ConfigIssueInvalidInitialPeers
				}
			}
			config.InitialPeers, config.InitialPeersSHA256 = prepared, sha256.Sum256(input.InitialPeers)
		}
	}
	for _, text := range input.Addresses {
		address, err := netip.ParsePrefix(text)
		if err != nil || address.Bits() == 0 || !address.Addr().IsGlobalUnicast() || address.Addr().Is4In6() {
			return domain.Config{}, domain.ConfigIssueInvalidAddresses
		}
		if address.Addr().Is6() && config.MTU < 1280 {
			return domain.Config{}, domain.ConfigIssueInvalidMTU
		}
		for _, existing := range config.Addresses {
			if existing.Addr() == address.Addr() {
				return domain.Config{}, domain.ConfigIssueDuplicateAddress
			}
		}
		config.Addresses = append(config.Addresses, address)
	}
	return config, nil
}

func decodeIssue(err error) domain.ConfigIssue {
	var base64Err base64.CorruptInputError
	if errors.As(err, &base64Err) {
		return domain.ConfigIssueInvalidPrivateKey
	}
	var field *json.UnmarshalTypeError
	if errors.As(err, &field) {
		switch field.Field {
		case "private_key":
			return domain.ConfigIssueInvalidPrivateKey
		case "addresses":
			return domain.ConfigIssueInvalidAddresses
		case "mtu":
			return domain.ConfigIssueInvalidMTU
		case "listen_port":
			return domain.ConfigIssueInvalidListenPort
		}
	}
	return domain.ConfigIssueInvalidJSON
}
