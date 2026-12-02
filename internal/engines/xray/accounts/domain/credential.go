package domain

type Peer struct {
	PublicKey    string   `json:"public_key"`
	PreSharedKey string   `json:"pre_shared_key,omitempty"`
	AllowedIPs   []string `json:"allowed_ips"`
	KeepAlive    uint16   `json:"keep_alive,omitempty"`
}

// Credential uses the protocol's fields only. A WireGuard peer carries public
// material and its optional PSK, never a private key.
type Credential struct {
	Protocol Protocol `json:"protocol"`
	UUID     string   `json:"uuid,omitempty"`
	Flow     *string  `json:"flow,omitempty"`
	Password string   `json:"password,omitempty"`
	Method   string   `json:"method,omitempty"`
	Key      string   `json:"key,omitempty"`
	Auth     string   `json:"auth,omitempty"`
	Peer     *Peer    `json:"peer,omitempty"`
}

type AccountInput struct {
	Email       string       `json:"email"`
	UUID        *string      `json:"uuid,omitempty"`
	Flow        *string      `json:"flow,omitempty"`
	Credential  *Credential  `json:"credential,omitempty"`
	Assignments []Assignment `json:"assignments,omitempty"`
}
