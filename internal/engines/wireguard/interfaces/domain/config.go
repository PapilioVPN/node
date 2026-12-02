package domain

import (
	"crypto/ecdh"
	"crypto/sha256"
	"net/netip"

	"github.com/PapilioVPN/node/internal/engines/wireguard/peers/domain"
)

type Config struct {
	PrivateKey         [32]byte
	Addresses          []netip.Prefix
	ListenPort         uint16
	MTU                uint32
	InitialPeers       []domain.Peer
	InitialPeersSHA256 [32]byte
}

func (config Config) PublicKey() [32]byte {
	key, _ := ecdh.X25519().NewPrivateKey(config.PrivateKey[:])
	return [32]byte(key.PublicKey().Bytes())
}

type FixedConfig struct {
	PrivateKeySHA256   [32]byte       `json:"private_key_sha256"`
	Addresses          []netip.Prefix `json:"addresses"`
	ListenPort         uint16         `json:"listen_port"`
	InitialPeersSHA256 [32]byte       `json:"initial_peers_sha256,omitzero"`
}

func (config Config) Fixed() FixedConfig {
	return FixedConfig{
		PrivateKeySHA256:   sha256.Sum256(config.PrivateKey[:]),
		Addresses:          config.Addresses,
		ListenPort:         config.ListenPort,
		InitialPeersSHA256: config.InitialPeersSHA256,
	}
}
