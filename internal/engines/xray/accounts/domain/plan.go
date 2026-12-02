package domain

type PreparedAccount struct {
	Level uint32
	Email string
	Name  string
	Key
	KeepVersion bool
	Value       []byte
}

// PlannedMember describes the accepted membership of a named account after a plan.
type PlannedMember struct {
	Name        string
	Keep        bool
	Replacement *PreparedAccount
}
