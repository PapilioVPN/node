package bridge

import (
	"errors"
	"strings"

	"github.com/PapilioVPN/node/internal/engines/xray/stats/domain"
	v1 "github.com/PapilioVPN/node/internal/host/bridge/grpc/proto/v1"
	"google.golang.org/grpc/codes"
)

func TrafficRequest(in *v1.StatRequest) (domain.TrafficRequest, error) {
	out := domain.TrafficRequest{Reset: in.GetReset_()}
	switch in.GetType() {
	case v1.StatType_Outbounds:
		out.Scope = domain.Outbound
	case v1.StatType_Outbound:
		out.Scope, out.Name = domain.Outbound, in.GetName()
	case v1.StatType_Inbounds:
		out.Scope = domain.Inbound
	case v1.StatType_Inbound:
		out.Scope, out.Name = domain.Inbound, in.GetName()
	case v1.StatType_UsersStat:
		out.Scope = domain.User
	case v1.StatType_UserStat:
		out.Scope, out.Name = domain.User, in.GetName()
	default:
		return domain.TrafficRequest{}, domain.ErrTrafficSelection
	}
	switch in.GetType() {
	case v1.StatType_Outbound, v1.StatType_Inbound, v1.StatType_UserStat:
		if out.Name == "" || strings.ContainsRune(out.Name, 0) {
			return domain.TrafficRequest{}, domain.ErrTrafficSelection
		}
	}
	return out, nil
}

func TrafficResponse(counters []domain.Counter) *v1.StatResponse {
	out := &v1.StatResponse{Stats: make([]*v1.Stat, len(counters))}
	for i, counter := range counters {
		out.Stats[i] = &v1.Stat{Name: counter.Name, Link: "traffic", Type: string(counter.Direction), Value: counter.Bytes}
	}
	return out
}

func TrafficStatus(err error) (codes.Code, string) {
	switch {
	case errors.Is(err, domain.ErrTrafficSelection):
		return codes.InvalidArgument, domain.ErrTrafficSelection.Error()
	case errors.Is(err, domain.ErrResetBusy):
		return codes.ResourceExhausted, domain.ErrResetBusy.Error()
	case errors.Is(err, domain.ErrResetTargets):
		return codes.Internal, domain.ErrResetTargets.Error()
	case errors.Is(err, domain.ErrResetLimit):
		return codes.ResourceExhausted, domain.ErrResetLimit.Error()
	}
	code, message := statusFor(err, "read traffic stats")
	if errors.Is(err, domain.ErrResetIncomplete) {
		return code, domain.ErrResetIncomplete.Error()
	}
	return code, message
}
