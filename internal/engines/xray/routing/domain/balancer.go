package domain

type BalancerInfo struct {
	OverrideTarget *string
	// A nil slice means Xray did not report targets. An empty non-nil list
	// means Xray reported zero targets.
	ReportedTargets []string
}
