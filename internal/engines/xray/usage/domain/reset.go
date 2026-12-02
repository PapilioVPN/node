package domain

type Counter struct {
	ID        string
	Scope     Scope
	Name      string
	Direction Direction
}

type CounterPair struct {
	ID    string
	Scope Scope
	Name  string
}

type DirectionReset struct {
	Effect        ResetEffect
	PreviousBytes int64
}

type PairReset struct {
	Uplink, Downlink DirectionReset
}

type ScopeReset struct {
	ID          string
	Scope       Scope
	MaxCounters uint32
}

type CounterReset struct {
	Name      string
	Direction Direction
	DirectionReset
}
