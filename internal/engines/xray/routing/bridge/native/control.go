package native

import (
	"context"
	"errors"

	"github.com/PapilioVPN/node/internal/engines/xray/routing/domain"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

const (
	overrideMethod = "/xray.app.router.command.RoutingService/OverrideBalancerTarget"
)

var (
	// A sent mutation is never eligible for grpc-go's replay buffer.
	mutationOptions = []grpc.CallOption{grpc.StaticMethod(), grpc.MaxCallRecvMsgSize(1024), grpc.MaxRetryRPCBufferSize(0)}
)

func (c *Client) OverrideBalancerTarget(ctx context.Context, id, tag, target string) error {
	request := &OverrideBalancerTargetRequest{BalancerTag: tag, Target: target}
	return c.mutate(ctx, id, overrideMethod, request, func(err error) error {
		if exactNativeError(err, "app/router: cannot find tag") {
			return domain.ErrBalancerNotFound
		}
		return nil
	})
}

func (c *Client) mutate(ctx context.Context, id, method string, request any, rejected func(error) error) error {
	return c.withMutation(ctx, id, func(conn *grpc.ClientConn) error {
		return c.sendMutation(ctx, id, conn, method, request, rejected)
	})
}

func (c *Client) withMutation(ctx context.Context, id string, run func(*grpc.ClientConn) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if !c.mutation.TryLock() {
		return domain.ErrMutationBusy
	}
	defer c.mutation.Unlock()

	conn, err := c.instances.NativeConnection(id)
	if err != nil {
		return err
	}
	if c.fenced == conn {
		return domain.ErrMutationFenced
	}
	c.fenced = nil
	return run(conn)
}

func (c *Client) sendMutation(ctx context.Context, id string, conn *grpc.ClientConn, method string, request any, rejected func(error) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	err := conn.Invoke(localDeadlineContext{ctx}, method, request, &emptypb.Empty{}, mutationOptions...)
	if err != nil {
		if exactNativeError(err, "app/router/command: unsupported router implementation") ||
			exactNativeError(err, "common: not enough information for making a decision") {
			return errors.Join(domain.ErrUnsupported, err)
		}
		if rejected != nil {
			if cause := rejected(err); cause != nil {
				return errors.Join(cause, err)
			}
		}
		c.fenced = conn
		return errors.Join(domain.ErrMutationUnknown, err)
	}
	current, err := c.instances.NativeConnection(id)
	if err != nil || current != conn {
		return errors.Join(domain.ErrMutationUnknown, err)
	}
	return nil
}

// The pinned router sends plain Go errors through gRPC Unknown.
func exactNativeError(err error, message string) bool {
	if err == nil {
		return false
	}
	nativeStatus, ok := status.FromError(err)
	return ok && nativeStatus.Code() == codes.Unknown && nativeStatus.Message() == message
}
