package domain

type UsersChunk struct {
	Scope       Scope
	InboundTags []string
	Index       uint32
	Last        bool
	Accounts    []AccountInput
}
