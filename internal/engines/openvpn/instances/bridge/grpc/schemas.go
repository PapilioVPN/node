package grpc

import (
	"context"
	"errors"

	accessdomain "github.com/PapilioVPN/node/internal/engines/openvpn/access/domain"
	pb "github.com/PapilioVPN/node/internal/engines/openvpn/instances/bridge/grpc/proto/v1"
	"github.com/PapilioVPN/node/internal/engines/openvpn/instances/domain"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func instanceResult(value domain.Status, err error) (*pb.OpenVPNInstanceStatus, error) {
	r := &pb.OpenVPNInstanceStatus{
		Id: value.ID, State: instanceState(value.State), NodeVersion: value.NodeVersion,
		OpenvpnVersion: value.OpenVPNVersion, ExecutionId: value.ExecutionID, StartAction: startAction(value.StartAction),
	}
	if value.AppliedConfigSHA256 != "" {
		r.AppliedConfigSha256 = new(value.AppliedConfigSHA256)
	}
	if err == nil {
		return r, nil
	}
	failure := rpcError(err)
	if value.ID != "" {
		if detailed, err := failure.WithDetails(r); err == nil {
			failure = detailed
		}
	}
	return nil, failure.Err()
}

func rpcError(err error) *status.Status {
	switch {
	case errors.Is(err, accessdomain.ErrRevocationDisabled):
		return status.New(codes.FailedPrecondition, accessdomain.ErrRevocationDisabled.Error())
	case errors.Is(err, accessdomain.ErrRevocationRejected):
		return status.New(codes.InvalidArgument, accessdomain.ErrRevocationRejected.Error())
	case errors.Is(err, accessdomain.ErrRevocationUnavailable):
		return status.New(codes.Unavailable, accessdomain.ErrRevocationUnavailable.Error())
	case errors.Is(err, domain.ErrSessionNotFound):
		return status.New(codes.NotFound, domain.ErrSessionNotFound.Error())
	case errors.Is(err, domain.ErrNotReady):
		return status.New(codes.FailedPrecondition, domain.ErrNotReady.Error())
	case errors.Is(err, domain.ErrExecutionChanged):
		return status.New(codes.FailedPrecondition, domain.ErrExecutionChanged.Error())
	case errors.Is(err, domain.ErrManagement):
		return status.New(codes.Unavailable, domain.ErrManagement.Error())
	case errors.Is(err, domain.ErrNotFound):
		return status.New(codes.NotFound, domain.ErrNotFound.Error())
	case errors.Is(err, domain.ErrBusy):
		return status.New(codes.Aborted, domain.ErrBusy.Error())
	case errors.Is(err, domain.ErrTooLarge):
		return status.New(codes.ResourceExhausted, domain.ErrTooLarge.Error())
	case errors.Is(err, domain.ErrRejected):
		return status.New(codes.InvalidArgument, domain.ErrRejected.Error())
	case errors.Is(err, context.DeadlineExceeded):
		return status.New(codes.DeadlineExceeded, "openvpn operation deadline exceeded")
	case errors.Is(err, context.Canceled):
		return status.New(codes.Canceled, "openvpn operation canceled")
	case errors.Is(err, domain.ErrSourceUnavailable):
		return status.New(codes.Unavailable, domain.ErrSourceUnavailable.Error())
	case errors.Is(err, domain.ErrCheckFailed):
		return status.New(codes.Unavailable, domain.ErrCheckFailed.Error())
	case errors.Is(err, domain.ErrStopFailed):
		return status.New(codes.Unavailable, domain.ErrStopFailed.Error())
	default:
		return status.New(codes.Unavailable, domain.ErrStartFailed.Error())
	}
}

func instanceState(s domain.State) pb.OpenVPNInstanceState {
	switch s {
	case domain.Stopped:
		return pb.OpenVPNInstanceState_OPEN_VPN_INSTANCE_STATE_STOPPED
	case domain.Starting:
		return pb.OpenVPNInstanceState_OPEN_VPN_INSTANCE_STATE_STARTING
	case domain.Ready:
		return pb.OpenVPNInstanceState_OPEN_VPN_INSTANCE_STATE_READY
	case domain.Stopping:
		return pb.OpenVPNInstanceState_OPEN_VPN_INSTANCE_STATE_STOPPING
	case domain.Failed:
		return pb.OpenVPNInstanceState_OPEN_VPN_INSTANCE_STATE_FAILED
	default:
		return pb.OpenVPNInstanceState_OPEN_VPN_INSTANCE_STATE_UNSPECIFIED
	}
}

func startAction(action domain.StartAction) pb.OpenVPNStartAction {
	switch action {
	case domain.Started:
		return pb.OpenVPNStartAction_OPEN_VPN_START_ACTION_STARTED
	case domain.Heartbeat:
		return pb.OpenVPNStartAction_OPEN_VPN_START_ACTION_HEARTBEAT
	case domain.Restarted:
		return pb.OpenVPNStartAction_OPEN_VPN_START_ACTION_RESTARTED
	case domain.Recovered:
		return pb.OpenVPNStartAction_OPEN_VPN_START_ACTION_RECOVERED
	default:
		return pb.OpenVPNStartAction_OPEN_VPN_START_ACTION_UNSPECIFIED
	}
}

func issueCode(code string) pb.OpenVPNConfigIssueCode {
	switch code {
	case "invalid_source":
		return pb.OpenVPNConfigIssueCode_OPEN_VPN_CONFIG_ISSUE_CODE_INVALID_SOURCE
	case "unsupported_directive":
		return pb.OpenVPNConfigIssueCode_OPEN_VPN_CONFIG_ISSUE_CODE_UNSUPPORTED_DIRECTIVE
	case "options_rejected":
		return pb.OpenVPNConfigIssueCode_OPEN_VPN_CONFIG_ISSUE_CODE_OPTIONS_REJECTED
	default:
		return pb.OpenVPNConfigIssueCode_OPEN_VPN_CONFIG_ISSUE_CODE_UNSPECIFIED
	}
}
