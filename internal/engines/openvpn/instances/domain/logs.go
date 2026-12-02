package domain

type Log struct {
	Sequence  uint64 `json:"sequence,string"`
	Timestamp int64  `json:"timestamp"`
	Level     string `json:"level"`
	Message   string `json:"message"`
}

type LogBatch struct {
	ExecutionID string `json:"execution_id"`
	Dropped     uint64 `json:"dropped,string,omitempty"`
	Entries     []Log  `json:"entries"`
}
