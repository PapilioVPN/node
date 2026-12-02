package domain

import "errors"

var (
	ErrInvalid          = errors.New("invalid Xray routing request")
	ErrBalancerNotFound = errors.New("Xray balancer not found")
	ErrBusy             = errors.New("too many Xray routing reads")
	ErrTooLarge         = errors.New("Xray routing response exceeds the size limit")
	ErrUnavailable      = errors.New("Xray routing state unavailable")
)

var (
	ErrNoRoute         = errors.New("Xray found no matching route")
	ErrMutationUnknown = errors.New("Xray routing mutation outcome is unknown")
	ErrMutationFenced  = errors.New("Xray routing mutations are suspended for this execution")
	ErrMutationBusy    = errors.New("another Xray routing mutation is in progress")
	ErrUnsupported     = errors.New("Xray router does not support this operation")
)

var ErrRuleExists = errors.New("Xray routing rule tag already exists")
