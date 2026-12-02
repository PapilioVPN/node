package domain

type RevocationStatus struct {
	Number       string `json:"number"`
	SHA256       string `json:"sha256"`
	NextUpdate   int64  `json:"next_update"`
	RevokedCount int    `json:"revoked_count"`
}

const MaxRevocationBytes = 1 << 20
