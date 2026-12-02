package domain

type ConfigRequest struct {
	ID string
	// Nil selects the configured file. A non-nil empty source is invalid.
	Source []byte
}
