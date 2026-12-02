package domain

type Request struct {
	ID     string
	Source []byte
}

type Result struct {
	ID    string
	Issue Issue
}
