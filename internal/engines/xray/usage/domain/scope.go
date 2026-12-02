package domain

type Scope string

const (
	User     Scope = "user"
	Inbound  Scope = "inbound"
	Outbound Scope = "outbound"
)

func (scope Scope) Valid() bool {
	switch scope {
	case User, Inbound, Outbound:
		return true
	default:
		return false
	}
}
