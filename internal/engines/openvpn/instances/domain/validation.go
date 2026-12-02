package domain

type Issue struct {
	Code string
	Line uint32
}

type Validation struct {
	ID    string
	Issue Issue
}
