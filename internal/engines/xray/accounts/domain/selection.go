package domain

// InboundSnapshot describes complete named membership to initialize on startup.
type InboundSnapshot struct {
	InboundTag string
	Accounts   []AccountInput
}

type Assignment struct {
	InboundTag string     `json:"inbound_tag"`
	Credential Credential `json:"credential"`
}
