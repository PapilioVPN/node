package domain

type RuleMode string

const (
	AppendRule   RuleMode = "append"
	ReplaceRules RuleMode = "replace"
)
