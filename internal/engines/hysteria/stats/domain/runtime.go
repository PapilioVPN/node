package domain

type Runtime struct {
	Execution          uint64
	ReadySinceUnixNano int64
	UptimeSeconds      uint64
}
