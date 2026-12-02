package grpc

//go:generate protoc -I . -I ../../../../../.. --go_out=. --go_opt=paths=source_relative --go-grpc_out=. --go-grpc_opt=paths=source_relative proto/v1/instances.proto

import (
	"context"
	"errors"

	"github.com/PapilioVPN/node/internal/engines/xray/instances/bridge/grpc/proto/v1"
	"github.com/PapilioVPN/node/internal/engines/xray/instances/domain"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func response(result domain.Status, err error) (*instancesv1.XrayInstanceStatus, error) {
	var observed *instancesv1.XrayInstanceStatus
	if result.ID != "" {
		observed = encodeStatus(result)
	}
	if err == nil {
		return observed, nil
	}
	var failure *domain.StartError
	if errors.As(err, &failure) {
		return nil, startFailureStatus(failure, observed)
	}
	base := publicStatus(err)
	if observed != nil {
		withDetails, detailErr := base.WithDetails(observed)
		if detailErr == nil {
			return nil, withDetails.Err()
		}
	}
	return nil, base.Err()
}

func publicStatus(err error) *status.Status {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return status.New(codes.NotFound, domain.ErrNotFound.Error())
	case errors.Is(err, domain.ErrInvalidStart):
		return status.New(codes.InvalidArgument, domain.ErrInvalidStart.Error())
	case errors.Is(err, domain.ErrBusy):
		return status.New(codes.Aborted, domain.ErrBusy.Error())
	case errors.Is(err, domain.ErrUnavailable):
		return status.New(codes.Unavailable, domain.ErrUnavailable.Error())
	case errors.Is(err, context.Canceled):
		return status.New(codes.Canceled, "xray operation canceled")
	case errors.Is(err, context.DeadlineExceeded):
		return status.New(codes.DeadlineExceeded, "xray operation deadline exceeded")
	case errors.Is(err, domain.ErrStopFailed):
		return status.New(codes.Unavailable, domain.ErrStopFailed.Error())
	default:
		return status.New(codes.Unavailable, "xray instance unavailable")
	}
}

func encodeStatus(result domain.Status) *instancesv1.XrayInstanceStatus {
	var state instancesv1.XrayInstanceState
	switch result.State {
	case domain.Stopped:
		state = instancesv1.XrayInstanceState_XRAY_INSTANCE_STATE_STOPPED
	case domain.Starting:
		state = instancesv1.XrayInstanceState_XRAY_INSTANCE_STATE_STARTING
	case domain.Ready:
		state = instancesv1.XrayInstanceState_XRAY_INSTANCE_STATE_READY
	case domain.Stopping:
		state = instancesv1.XrayInstanceState_XRAY_INSTANCE_STATE_STOPPING
	case domain.Failed:
		state = instancesv1.XrayInstanceState_XRAY_INSTANCE_STATE_FAILED
	}
	var action instancesv1.XrayStartAction
	switch result.StartAction {
	case domain.Started:
		action = instancesv1.XrayStartAction_XRAY_START_ACTION_STARTED
	case domain.Heartbeat:
		action = instancesv1.XrayStartAction_XRAY_START_ACTION_HEARTBEAT
	case domain.Restarted:
		action = instancesv1.XrayStartAction_XRAY_START_ACTION_RESTARTED
	case domain.Recovered:
		action = instancesv1.XrayStartAction_XRAY_START_ACTION_RECOVERED
	case domain.LiveUpdated:
		action = instancesv1.XrayStartAction_XRAY_START_ACTION_LIVE_UPDATED
	case domain.RestartedAfterLiveFailure:
		action = instancesv1.XrayStartAction_XRAY_START_ACTION_RESTARTED_AFTER_LIVE_FAILURE
	case domain.LiveUpdateFailed:
		action = instancesv1.XrayStartAction_XRAY_START_ACTION_LIVE_UPDATE_FAILED
	}
	observed := &instancesv1.XrayInstanceStatus{Id: result.ID, State: state, XrayVersion: result.XrayVersion,
		NodeVersion: result.NodeVersion, StartAction: action}
	if !result.LeaseExpiresAt.IsZero() {
		observed.KeepAliveExpiresAt = timestamppb.New(result.LeaseExpiresAt)
	}
	if result.AppliedConfigSHA256 != "" {
		observed.AppliedConfigSha256 = new(result.AppliedConfigSHA256)
	}
	return observed
}

func startFailureStatus(failure *domain.StartError, observed *instancesv1.XrayInstanceStatus) error {
	var reason instancesv1.XrayStartFailureReason
	code := codes.Unavailable
	switch failure.Reason {
	case domain.LaunchFailed:
		reason = instancesv1.XrayStartFailureReason_XRAY_START_FAILURE_REASON_LAUNCH_FAILED
	case domain.ExitedBeforeReady:
		reason = instancesv1.XrayStartFailureReason_XRAY_START_FAILURE_REASON_EXITED_BEFORE_READY
	case domain.ReadinessTimeout:
		reason = instancesv1.XrayStartFailureReason_XRAY_START_FAILURE_REASON_READINESS_TIMEOUT
	case domain.ReadinessFailed:
		reason = instancesv1.XrayStartFailureReason_XRAY_START_FAILURE_REASON_READINESS_FAILED
	case domain.ConfigRejected:
		reason = instancesv1.XrayStartFailureReason_XRAY_START_FAILURE_REASON_CONFIG_REJECTED
		code = codes.InvalidArgument
	case domain.ConfigCheckFailed:
		reason = instancesv1.XrayStartFailureReason_XRAY_START_FAILURE_REASON_CONFIG_CHECK_FAILED
	case domain.InitialAccountsFailed:
		reason = instancesv1.XrayStartFailureReason_XRAY_START_FAILURE_REASON_INITIAL_ACCOUNTS_FAILED
	case domain.LiveApplyFailed:
		reason = instancesv1.XrayStartFailureReason_XRAY_START_FAILURE_REASON_LIVE_APPLY_FAILED
	}
	base := status.New(code, failure.Error())
	withDetails, err := base.WithDetails(&instancesv1.XrayStartFailure{
		Reason: reason, ExitCode: failure.ExitCode, Status: observed,
	})
	if err != nil {
		return base.Err()
	}
	return withDetails.Err()
}
