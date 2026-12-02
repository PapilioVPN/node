package domain

type Counter struct{ TX, RX uint64 }

type Entry struct {
	UserID string
	Counter
}
