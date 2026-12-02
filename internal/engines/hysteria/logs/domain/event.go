package domain

type Event struct {
	Execution        uint64 `json:"execution,string"`
	Sequence         uint64 `json:"sequence,string"`
	ReceivedUnixNano int64  `json:"received_unix_nano,string"`
	Name             string `json:"event"`
}
