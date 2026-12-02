package domain

type Rule struct {
	RuleTag     string
	OutboundTag string
}

type RuleChange struct {
	Source         []byte
	Mode           RuleMode
	ConfirmReplace bool
}
