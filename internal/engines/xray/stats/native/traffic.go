package native

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/PapilioVPN/node/internal/engines/xray/usage/domain"
	traffic "github.com/PapilioVPN/node/internal/engines/xray/usage/services"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	queryStats = "/xray.app.stats.command.StatsService/QueryStats"
)

var (
	namedTrafficOptions = []grpc.CallOption{grpc.StaticMethod(), grpc.MaxCallRecvMsgSize(256 << 10)}
	listTrafficOptions  = []grpc.CallOption{grpc.StaticMethod(), grpc.MaxCallRecvMsgSize(4 << 20)}
)

type activeInstances interface {
	NativeConnection(id string) (*grpc.ClientConn, error)
}

type Traffic struct {
	instances  activeInstances
	scopeBatch bool
	lists      trafficLists
}

func NewTraffic(instances activeInstances, scopeBatch bool) *Traffic {
	return &Traffic{instances: instances, scopeBatch: scopeBatch}
}

func (client *Traffic) Read(ctx context.Context, id string, scope domain.Scope, name string) (domain.Usage, error) {
	pattern := string(scope) + ">>>" + name + ">>>traffic>>>"
	counters, err := client.query(ctx, id, pattern, namedTrafficOptions)
	if err != nil {
		return domain.Usage{}, err
	}

	entry := domain.Usage{Name: name}
	for _, counter := range counters {
		direction, matches := strings.CutPrefix(counter.GetName(), pattern)
		if !matches {
			continue
		}
		switch direction {
		case "uplink":
			entry.UplinkBytes, entry.HasUplink = counter.GetValue(), true
		case "downlink":
			entry.DownlinkBytes, entry.HasDownlink = counter.GetValue(), true
		}
	}
	if !entry.HasUplink && !entry.HasDownlink {
		return domain.Usage{}, domain.ErrNotFound
	}
	return entry, nil
}

func (client *Traffic) List(ctx context.Context, id string, scope domain.Scope) ([]domain.Usage, error) {
	conn, err := client.instances.NativeConnection(id)
	if err != nil {
		return nil, err
	}
	prefix := string(scope) + ">>>"
	entries, err := client.lists.read(ctx, trafficListKey{conn: conn, scope: scope}, func(ctx context.Context) ([]domain.Usage, error) {
		counters, err := readTrafficCounters(ctx, conn, prefix, listTrafficOptions)
		if err != nil {
			return nil, err
		}
		return groupTraffic(prefix, counters), nil
	})
	if err != nil {
		return nil, err
	}
	if err := client.checkConnection(id, conn); err != nil {
		return nil, err
	}
	return entries, nil
}

// The pinned statistics handlers do not consult their server context. Keep
// the deadline local while forwarding cancellation to the native stream.
type localDeadlineContext struct{ context.Context }

func (localDeadlineContext) Deadline() (time.Time, bool) { return time.Time{}, false }

func (client *Traffic) query(ctx context.Context, id, pattern string, opts []grpc.CallOption) ([]*TrafficCounter, error) {
	conn, err := client.instances.NativeConnection(id)
	if err != nil {
		return nil, err
	}
	counters, err := readTrafficCounters(ctx, conn, pattern, opts)
	if err != nil {
		return nil, err
	}
	if err := client.checkConnection(id, conn); err != nil {
		return nil, err
	}
	return counters, nil
}

func (client *Traffic) checkConnection(id string, conn *grpc.ClientConn) error {
	current, err := client.instances.NativeConnection(id)
	if err != nil {
		return err
	}
	if current != conn {
		return domain.ErrUnavailable
	}
	return nil
}

func readTrafficCounters(ctx context.Context, conn *grpc.ClientConn, pattern string, opts []grpc.CallOption) ([]*TrafficCounter, error) {
	var reply QueryStatsResponse
	if err := conn.Invoke(localDeadlineContext{ctx}, queryStats, &QueryStatsRequest{Pattern: pattern}, &reply, opts...); err != nil {
		if cause := ctx.Err(); cause != nil {
			return nil, cause
		}
		if status.Code(err) == codes.ResourceExhausted {
			return nil, errors.Join(domain.ErrTooLarge, err)
		}
		return nil, err
	}
	return reply.GetStats(), nil
}

func groupTraffic(prefix string, counters []*TrafficCounter) []domain.Usage {
	grouped := make([]domain.Usage, 0, len(counters)/2)
	positions := make(map[string]int, cap(grouped))
	for _, counter := range counters {
		key, inScope := strings.CutPrefix(counter.GetName(), prefix)
		if !inScope {
			continue
		}
		name, direction := traffic.SplitCounter(key)
		if name == "" {
			continue
		}

		index, exists := positions[name]
		if !exists {
			index = len(grouped)
			positions[name] = index
			grouped = append(grouped, domain.Usage{Name: name})
		}
		entry := &grouped[index]
		if direction == domain.Uplink {
			entry.UplinkBytes, entry.HasUplink = counter.GetValue(), true
		} else {
			entry.DownlinkBytes, entry.HasDownlink = counter.GetValue(), true
		}
	}
	return grouped
}
