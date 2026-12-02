package domain

type DeltaInput struct {
	Upsert []Input  `json:"upsert"`
	Remove [][]byte `json:"remove"`
}

type Delta struct {
	Upsert []Peer
	Remove [][32]byte
}
