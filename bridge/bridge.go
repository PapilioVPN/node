// Package bridge is the typed Go client for Main Node.
package bridge

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"path/filepath"
	"time"

	"github.com/PapilioVPN/node/internal/grpcapi/nodev1"
	"github.com/PapilioVPN/node/internal/host"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
)

type Health = host.Health
type Stats = host.Stats
type Info = host.Info
type Capacity = host.Capacity
type Load = host.Load
type Filesystem = host.Filesystem
type Interface = host.Interface
type Engine = host.Engine

// Client can be reused for concurrent calls to one Main Node.
type Client struct {
	http *http.Client
	grpc nodev1.HostClient
}

// New prepares an HTTP client for the private Unix socket.
func New(socket string) (*Client, error) {
	if !filepath.IsAbs(socket) {
		return nil, errors.New("HTTP socket path must be absolute")
	}
	dialer := &net.Dialer{}
	return &Client{http: &http.Client{
		Timeout: 5 * time.Second,
		Transport: &http.Transport{
			DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
				return dialer.DialContext(ctx, "unix", socket)
			},
			IdleConnTimeout: 30 * time.Second,
		},
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse },
	}}, nil
}

// NewGRPC borrows the caller's configured Main Node connection.
func NewGRPC(connection grpc.ClientConnInterface) (*Client, error) {
	if connection == nil {
		return nil, errors.New("gRPC connection is required")
	}
	return &Client{grpc: nodev1.NewHostClient(connection)}, nil
}

// CloseIdleConnections releases HTTP idle sockets. The caller owns the gRPC connection.
func (c *Client) CloseIdleConnections() {
	if c.http != nil {
		c.http.CloseIdleConnections()
	}
}

// Health reports whether the last host observation is fresh.
func (c *Client) Health(ctx context.Context) (Health, error) {
	if c.grpc != nil {
		value, err := c.grpc.Health(ctx, &emptypb.Empty{})
		if err != nil {
			return Health{}, err
		}
		return nodev1.DecodeHealth(value), nil
	}
	var value Health
	err := c.read(ctx, "/v1/host/health", &value, true)
	return value, err
}

// Stats reads the last completed host sample.
func (c *Client) Stats(ctx context.Context) (Stats, error) {
	if c.grpc != nil {
		value, err := c.grpc.Stats(ctx, &emptypb.Empty{})
		if err != nil {
			return Stats{}, err
		}
		return nodev1.DecodeStats(value), nil
	}
	var value Stats
	err := c.read(ctx, "/v1/host/stats", &value, false)
	return value, err
}

// Info reads host inventory on demand.
func (c *Client) Info(ctx context.Context) (Info, error) {
	if c.grpc != nil {
		value, err := c.grpc.Info(ctx, &emptypb.Empty{})
		if err != nil {
			return Info{}, err
		}
		return nodev1.DecodeInfo(value), nil
	}
	var value Info
	err := c.read(ctx, "/v1/host/info", &value, false)
	return value, err
}

// Engines reads the installed releases and current engine observations.
func (c *Client) Engines(ctx context.Context) ([]Engine, error) {
	if c.grpc != nil {
		value, err := c.grpc.Engines(ctx, &emptypb.Empty{})
		if err != nil {
			return nil, err
		}
		return nodev1.DecodeEngines(value), nil
	}
	var values []Engine
	err := c.read(ctx, "/v1/host/engines", &values, false)
	return values, err
}

func (c *Client) read(ctx context.Context, path string, out any, health bool) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://node"+path, nil)
	if err != nil {
		return err
	}
	response, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK && !(health && response.StatusCode == http.StatusServiceUnavailable) {
		return fmt.Errorf("%s: HTTP %d", path, response.StatusCode)
	}
	const limit = 1 << 20
	body, err := io.ReadAll(io.LimitReader(response.Body, limit+1))
	if err != nil {
		return err
	}
	if len(body) > limit {
		return fmt.Errorf("%s: response exceeds %d bytes", path, limit)
	}
	return json.Unmarshal(body, out)
}
