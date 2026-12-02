package domain

import (
	"github.com/PapilioVPN/node/internal/engines/wireguard/peers/domain"
)

type PeerDeltaChunk struct {
	domain.DeltaInput
	Name  string
	Index uint32
	Last  bool
	Bytes int // Encoded length where the transport does not bound the body itself.
}
