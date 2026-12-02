package domain

type State uint8

const (
	Stopped State = iota + 1
	Starting
	Ready
	Stopping
	Failed
)
