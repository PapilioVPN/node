package bridge

import (
	"context"
	"errors"
	"net/url"
	"time"

	"github.com/PapilioVPN/node/internal/engines/xray/stats/domain"
	"google.golang.org/grpc"
	"google.golang.org/grpc/backoff"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/connectivity"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

const sysStats = "/xray.app.stats.command.StatsService/GetSysStats"
const readTimeout = time.Second

// Client reads runtime statistics from one private Xray API socket.
type Client struct {
	conn *grpc.ClientConn
}

func Open(socket string) (*Client, error) {
	target := (&url.URL{Scheme: "unix", Path: socket}).String()
	reconnect := backoff.DefaultConfig
	reconnect.MaxDelay = 2 * time.Second
	conn, err := grpc.NewClient(target, grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithIdleTimeout(0), grpc.WithDisableRetry(),
		grpc.WithConnectParams(grpc.ConnectParams{Backoff: reconnect, MinConnectTimeout: readTimeout}),
		grpc.WithDefaultCallOptions(grpc.MaxCallRecvMsgSize(1024)))
	if err != nil {
		return nil, err
	}
	conn.Connect()
	return &Client{conn: conn}, nil
}

func (x *Client) started() bool {
	switch x.conn.GetState() {
	case connectivity.Ready:
		return true
	case connectivity.Idle:
		// When the established transport closes, grpc-go waits for the next
		// call or Connect before starting another connection.
		x.conn.Connect()
	}
	return false
}

func (x *Client) Read(ctx context.Context) (domain.Stats, error) {
	if !x.started() {
		return domain.Stats{}, domain.ErrStopped
	}
	ctx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()
	var response SysStatsResponse
	if err := x.conn.Invoke(ctx, sysStats, &emptypb.Empty{}, &response); err != nil {
		return domain.Stats{}, upstream(err)
	}
	return domain.Stats{
		NumGoroutine: response.NumGoroutine, NumGC: response.NumGc,
		Alloc: response.Alloc, TotalAlloc: response.TotalAlloc, Sys: response.Sys,
		Mallocs: response.Mallocs, Frees: response.Frees, LiveObjects: response.LiveObjects,
		PauseTotalNs: response.PauseTotalNs, Uptime: response.Uptime,
	}, nil
}

// Uptime is the narrow engine view used by the independent Host operation.
func (x *Client) Uptime(ctx context.Context) (seconds uint64, started bool, err error) {
	s, err := x.Read(ctx)
	return uint64(s.Uptime), !errors.Is(err, domain.ErrStopped) && status.Code(err) != codes.Unimplemented, err
}

func (x *Client) Close() error { return x.conn.Close() }

func upstream(err error) error {
	switch status.Code(err) {
	case codes.Unavailable:
		return domain.ErrStopped
	case codes.Canceled:
		return context.Canceled
	case codes.DeadlineExceeded:
		return context.DeadlineExceeded
	default:
		return err
	}
}
