package domain

type Session struct {
	ID            uint64 `json:"id,string"`
	CommonName    string `json:"common_name"`
	RemoteAddress string `json:"remote_address"`
	TunnelIPv4    string `json:"tunnel_ipv4,omitempty"`
	TunnelIPv6    string `json:"tunnel_ipv6,omitempty"`
	RXBytes       uint64 `json:"rx_bytes,string"`
	TXBytes       uint64 `json:"tx_bytes,string"`
	ConnectedAt   int64  `json:"connected_at"`
	Cipher        string `json:"cipher,omitempty"`
}

type SessionReport struct {
	ExecutionID string    `json:"execution_id"`
	ObservedAt  int64     `json:"observed_at"`
	Sessions    []Session `json:"sessions"`
}
