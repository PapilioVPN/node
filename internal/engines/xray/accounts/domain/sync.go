package domain

type SyncUsersRequest struct {
	Scope       Scope
	InboundTags []string
	Accounts    []AccountInput
}

type SyncUserRequest struct {
	Scope       Scope
	InboundTags []string
	Email       string
	UUID        *string
	Flow        *string
	Credential  *Credential
	Assignments []Assignment
}

type SyncResult struct {
	Outcome Outcome `json:"outcome"`
	Added   uint32  `json:"added"`
	Removed uint32  `json:"removed"`
	Failure string  `json:"failure,omitempty"`
}
