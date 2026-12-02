package domain

type Observation struct {
	Tag                 string
	Status              Status
	DelayMilliseconds   *int64
	LastSeenUnixSeconds *int64
	LastTryUnixSeconds  *int64
}

type Request struct {
	InstanceID string
	Tag        *string
}
