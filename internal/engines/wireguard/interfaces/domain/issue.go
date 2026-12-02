package domain

type ConfigIssue uint8

// These codes match WireGuardConfigIssue in the v1 API.
const (
	ConfigIssueNone                ConfigIssue = 0
	ConfigIssueInvalidJSON         ConfigIssue = 1
	ConfigIssueInvalidPrivateKey   ConfigIssue = 2
	ConfigIssueInvalidAddresses    ConfigIssue = 3
	ConfigIssueDuplicateAddress    ConfigIssue = 4
	ConfigIssueInvalidMTU          ConfigIssue = 5
	ConfigIssueInvalidListenPort   ConfigIssue = 6
	ConfigIssueInvalidInitialPeers ConfigIssue = 7
)

var configIssueCodes = [...]string{
	ConfigIssueNone:                "",
	ConfigIssueInvalidJSON:         "invalid_json",
	ConfigIssueInvalidPrivateKey:   "invalid_private_key",
	ConfigIssueInvalidAddresses:    "invalid_addresses",
	ConfigIssueDuplicateAddress:    "duplicate_address",
	ConfigIssueInvalidMTU:          "invalid_mtu",
	ConfigIssueInvalidListenPort:   "invalid_listen_port",
	ConfigIssueInvalidInitialPeers: "invalid_initial_peers",
}

func (issue ConfigIssue) Error() string {
	if int(issue) >= len(configIssueCodes) {
		return ErrInvalid.Error()
	}
	return configIssueCodes[issue]
}

func (issue ConfigIssue) Unwrap() error { return ErrInvalid }
