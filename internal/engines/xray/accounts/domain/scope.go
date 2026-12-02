package domain

type Scope struct {
	InstanceID string
	InboundTag string
}

type AddRequest struct {
	Scope Scope
	Email string
	UUID  string
}

type RemoveRequest struct {
	Scope Scope
	Email string
}
