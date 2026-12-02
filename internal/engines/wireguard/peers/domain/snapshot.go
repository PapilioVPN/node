package domain

// Snapshot is the peer configuration observed on one live device.
type Snapshot struct {
	PublicKey [32]byte
	Peers     []Peer
}
