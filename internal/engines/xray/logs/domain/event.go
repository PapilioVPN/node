package domain

type Event struct {
	Execution        uint64
	Sequence         uint64
	Source           Source
	ReceivedUnixNano int64
	Message          string // Immutable bytes, including any invalid UTF-8.
	Truncated        bool
}
