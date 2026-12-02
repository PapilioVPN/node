package bridge

import (
	"context"
	"fmt"
	"strings"

	"github.com/PapilioVPN/node/internal/engines/xray/stats/domain"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	queryStats      = "/xray.app.stats.command.StatsService/QueryStats"
	getStats        = "/xray.app.stats.command.StatsService/GetStats"
	maxTrafficBytes = 4 << 20
)

func scopePrefix(scope domain.Scope) string {
	switch scope {
	case domain.Outbound:
		return "outbound>>>"
	case domain.Inbound:
		return "inbound>>>"
	case domain.User:
		return "user>>>"
	default:
		return ""
	}
}

// Traffic queries Xray once. Group reset applies Xray's substring match before
// the response arrives; the response still projects canonical traffic records.
func (x *Client) Traffic(ctx context.Context, req domain.TrafficRequest) ([]domain.Counter, error) {
	prefix := scopePrefix(req.Scope)
	if prefix == "" || (req.Reset && req.Name != "") {
		return nil, domain.ErrTrafficSelection
	}
	if !x.started() {
		return nil, domain.ErrStopped
	}
	pattern := prefix
	if req.Name != "" {
		pattern += req.Name + ">>>traffic>>>"
	}
	ctx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()

	var response QueryStatsResponse
	err := x.conn.Invoke(ctx, queryStats, &QueryStatsRequest{Pattern: pattern, Reset_: req.Reset}, &response, grpc.MaxCallRecvMsgSize(maxTrafficBytes))
	if err != nil {
		if req.Reset {
			return nil, fmt.Errorf("%w: %w", domain.ErrResetIncomplete, upstream(err))
		}
		return nil, upstream(err)
	}
	out := make([]domain.Counter, 0, len(response.Stat))
	for _, counter := range response.Stat {
		name, direction, ok := trafficName(counter.GetName(), prefix)
		if !ok || (req.Name != "" && req.Name != name) {
			continue
		}
		out = append(out, domain.Counter{Name: name, Direction: direction, Bytes: counter.GetValue()})
	}
	return out, nil
}

func trafficName(raw, prefix string) (string, domain.Direction, bool) {
	tail, ok := strings.CutPrefix(raw, prefix)
	if !ok {
		return "", "", false
	}
	if name, ok := strings.CutSuffix(tail, ">>>traffic>>>uplink"); ok {
		return name, domain.Uplink, name != ""
	}
	if name, ok := strings.CutSuffix(tail, ">>>traffic>>>downlink"); ok {
		return name, domain.Downlink, name != ""
	}
	return "", "", false
}

// Clear swaps one canonical counter by its full name. A missing counter has
// no value and is not manufactured as zero.
func (x *Client) Clear(ctx context.Context, scope domain.Scope, counter domain.Counter) (int64, bool, error) {
	prefix := scopePrefix(scope)
	if prefix == "" || counter.Name == "" || (counter.Direction != domain.Uplink && counter.Direction != domain.Downlink) {
		return 0, false, domain.ErrTrafficSelection
	}
	if err := ctx.Err(); err != nil {
		return 0, false, err
	}
	if !x.started() {
		return 0, false, domain.ErrStopped
	}
	key := prefix + counter.Name + ">>>traffic>>>" + string(counter.Direction)
	ctx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()

	var response GetStatsResponse
	err := x.conn.Invoke(ctx, getStats, &GetStatsRequest{Name: key, Reset_: true}, &response, grpc.MaxCallRecvMsgSize(maxTrafficBytes))
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return 0, false, nil
		}
		return 0, false, upstream(err)
	}
	if response.Stat == nil || response.Stat.Name != key {
		return 0, false, status.Error(codes.Internal, "unexpected Xray counter acknowledgement")
	}
	return response.Stat.Value, true, nil
}
