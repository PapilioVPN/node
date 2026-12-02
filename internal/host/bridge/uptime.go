package bridge

import (
	"context"
	"net/url"
	"time"

	v1 "github.com/PapilioVPN/node/internal/host/bridge/grpc/proto/v1"
	"github.com/PapilioVPN/node/internal/host/domain"
	"google.golang.org/grpc"
	"google.golang.org/grpc/backoff"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/connectivity"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

const sysStats = "/xray.app.stats.command.StatsService/GetSysStats"
const uptimeTimeout = time.Second

// Xray reads uptime from one explicitly configured private API socket.
type Xray struct {
	conn *grpc.ClientConn
}

func OpenXray(socket string) (*Xray, error) {
	target := (&url.URL{Scheme: "unix", Path: socket}).String()
	reconnect := backoff.DefaultConfig
	reconnect.MaxDelay = 2 * time.Second
	conn, err := grpc.NewClient(target, grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithIdleTimeout(0), grpc.WithDisableRetry(),
		grpc.WithConnectParams(grpc.ConnectParams{Backoff: reconnect, MinConnectTimeout: uptimeTimeout}),
		grpc.WithDefaultCallOptions(grpc.MaxCallRecvMsgSize(1024)))
	if err != nil {
		return nil, err
	}
	conn.Connect()
	return &Xray{conn: conn}, nil
}

func (x *Xray) Started() bool {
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

func (x *Xray) Uptime(ctx context.Context) (uint64, error) {
	ctx, cancel := context.WithTimeout(ctx, uptimeTimeout)
	defer cancel()
	var response v1.SysStatsResponse
	if err := x.conn.Invoke(ctx, sysStats, &emptypb.Empty{}, &response); err != nil {
		switch status.Code(err) {
		case codes.Unavailable, codes.Unimplemented:
			return 0, domain.ErrBackendStopped
		default:
			return 0, err
		}
	}
	return uint64(response.GetUptime()), nil
}

func (x *Xray) Close() error { return x.conn.Close() }
