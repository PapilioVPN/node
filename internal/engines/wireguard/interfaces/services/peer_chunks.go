package services

import (
	"context"
	"errors"
	"io"
	"time"

	"github.com/PapilioVPN/node/internal/engines/wireguard/interfaces/domain"
	peersdomain "github.com/PapilioVPN/node/internal/engines/wireguard/peers/domain"
)

const PeerDeltaStreamTimeout = 30 * time.Second

// ApplyPeerDeltaChunks admits one collector across transports without taking
// ownership of the live link until a complete stream has been validated.
func (service *Service) ApplyPeerDeltaChunks(ctx context.Context, receive func() (domain.PeerDeltaChunk, error)) (peersdomain.Result, error) {
	if !service.collectingPeerDelta.CompareAndSwap(false, true) {
		return peersdomain.Result{}, domain.ErrPeerDeltaStreamBusy
	}
	defer service.collectingPeerDelta.Store(false)
	var input peersdomain.DeltaInput
	var name string
	var next uint32
	var size int
	var last bool
	for {
		chunk, err := receive()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return peersdomain.Result{}, err
		}
		count := len(chunk.Upsert) + len(chunk.Remove)
		if last || chunk.Index != next || chunk.Name == "" || count == 0 {
			return peersdomain.Result{}, peersdomain.ErrInvalid
		}
		if next == 0 {
			name = chunk.Name
		} else if chunk.Name != name {
			return peersdomain.Result{}, peersdomain.ErrInvalid
		}
		if chunk.Bytes > MaxConfigBytes-size || count > peersdomain.MaxPeers-len(input.Upsert)-len(input.Remove) {
			return peersdomain.Result{}, domain.ErrPeerDeltaStreamSize
		}
		size += chunk.Bytes
		input.Upsert = append(input.Upsert, chunk.Upsert...)
		input.Remove = append(input.Remove, chunk.Remove...)
		next++
		last = chunk.Last
	}
	if err := ctx.Err(); err != nil {
		return peersdomain.Result{}, err
	}
	if !last {
		return peersdomain.Result{}, peersdomain.ErrInvalid
	}
	return service.ApplyPeerDelta(ctx, name, input)
}
