package native

import (
	"context"
	"errors"
	"iter"
	"maps"
	"sync/atomic"

	"github.com/PapilioVPN/node/internal/engines/xray/accounts/domain"
	membership "github.com/PapilioVPN/node/internal/engines/xray/accounts/services"
	instancesdomain "github.com/PapilioVPN/node/internal/engines/xray/instances/domain"
	"golang.org/x/sync/semaphore"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/emptypb"
)

const (
	HandlerService          = "/xray.app.proxyman.command.HandlerService/"
	AlterInboundMethod      = HandlerService + "AlterInbound"
	CountUsersMethod        = HandlerService + "GetInboundUsersCount"
	listInbounds            = HandlerService + "ListInbounds"
	AddUserOperationType    = "xray.app.proxyman.command.AddUserOperation"
	RemoveUserOperationType = "xray.app.proxyman.command.RemoveUserOperation"
)

type activeInstances interface {
	NativeConnection(string) (*grpc.ClientConn, error)
}

type syncExclusions struct {
	conn *grpc.ClientConn
	tags map[string]bool
}

type Client struct {
	instances activeInstances
	loading   *semaphore.Weighted
	cached    atomic.Pointer[inventory]
	mutation  *semaphore.Weighted
	accepted  atomic.Pointer[acceptedMembership]
	recovery  *recoveryStore
	excluded  atomic.Pointer[syncExclusions]
}

func New(instances activeInstances) *Client {
	return &Client{instances: instances, loading: semaphore.NewWeighted(1), mutation: semaphore.NewWeighted(1)}
}

func (c *Client) Add(ctx context.Context, scope domain.Scope, account domain.Account) error {
	return c.edit(ctx, scope, true, func(e *editor) error {
		prepared, err := e.Prepare(account.Email, domain.Credential{Protocol: domain.VLESS, UUID: account.ID.String()})
		if err != nil {
			return err
		}
		return e.Add(prepared)
	})
}

func (c *Client) Remove(ctx context.Context, scope domain.Scope, email string) error {
	return c.edit(ctx, scope, true, func(e *editor) error { return e.Remove(domain.NameKey(email)) })
}

func (c *Client) Edit(ctx context.Context, instanceID string, tags []string, apply func(membership.EditSession) error) error {
	return c.editInbounds(ctx, instanceID, tags, false, apply)
}

func (c *Client) edit(ctx context.Context, scope domain.Scope, vlessOnly bool, apply func(*editor) error) error {
	return c.editInbounds(ctx, scope.InstanceID, []string{scope.InboundTag}, vlessOnly,
		func(session membership.EditSession) error { return apply(session.Inbounds()[0].(*editor)) })
}

func (c *Client) editInbounds(ctx context.Context, instanceID string, tags []string, vlessOnly bool, apply func(membership.EditSession) error) error {
	if !c.mutation.TryAcquire(1) {
		return domain.ErrBusy
	}
	defer c.mutation.Release(1)

	conn, err := c.connection(instanceID)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	var excluded map[string]bool
	if policy := c.excluded.Load(); !vlessOnly && policy != nil && policy.conn == conn {
		excluded = policy.tags
	}
	session := &editSession{editors: make([]membership.Editor, len(tags))}
	var state *inventory
	for i, tag := range tags {
		if excluded[tag] {
			continue
		}
		if state == nil {
			state, err = c.inventoryOn(ctx, instanceID, conn)
			if err != nil {
				return err
			}
			if !vlessOnly {
				session.accepted = c.accepted.Load()
			}
		}
		e, err := c.openEditor(ctx, state, domain.Scope{InstanceID: instanceID, InboundTag: tag}, vlessOnly)
		if err != nil {
			return err
		}
		e.session = session
		session.editors[i] = e
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if !c.current(instanceID, conn) {
		return domain.ErrUnavailable
	}
	if err := apply(session); err != nil {
		return err
	}
	return session.publish(c)
}

func (c *Client) openEditor(ctx context.Context, state *inventory, scope domain.Scope, vlessOnly bool) (*editor, error) {
	entry, err := state.selectInbound(scope.InboundTag, vlessOnly)
	if err != nil {
		return nil, err
	}
	if entry.ambiguous {
		return nil, domain.ErrAmbiguous
	}
	if entry.uncertain {
		return nil, domain.ErrFenced
	}
	return &editor{client: c, ctx: ctx, scope: scope, state: state, entry: entry}, nil
}

type editor struct {
	client  *Client
	ctx     context.Context
	scope   domain.Scope
	state   *inventory
	entry   *inboundAccounts
	session *editSession
}

func (e *editor) Name(email string) (string, error) { return e.entry.name(email) }

func (e *editor) Named() iter.Seq2[string, domain.Key] { return maps.All(e.entry.names) }

func (e *editor) Capacity() int { return maxAccounts - e.state.size }

func (e *editor) Lookup(name string) (domain.Key, bool) {
	key, found := e.entry.names[name]
	return key, found
}

func (e *editor) HasID(id domain.IDKey) bool {
	_, found := e.entry.ids[id]
	return found
}

func (e *editor) Prepare(email string, c domain.Credential) (domain.PreparedAccount, error) {
	return e.entry.prepare(email, c)
}

func (e *editor) Add(account domain.PreparedAccount) error {
	if _, exists := e.entry.names[account.Name]; exists || e.HasID(account.Identity) {
		return domain.ErrExists
	}
	if e.state.size >= maxAccounts {
		return domain.ErrTooLarge
	}
	user := e.user(account)
	operation, err := pack(AddUserOperationType, &AddUserOperation{User: user})
	if err != nil {
		return err
	}
	if err := e.client.alter(e.ctx, e.scope, e.state.conn, e.entry, operation); err != nil {
		return err
	}
	e.entry.names[account.Name] = account.Key
	e.entry.records[account.Name] = user
	e.entry.ids[account.Identity] = struct{}{}
	e.state.size++
	return nil
}

func (e *editor) Remove(name string) error {
	key, exists := e.entry.names[name]
	if !exists {
		return domain.ErrAccountMissing
	}

	operation, err := pack(RemoveUserOperationType, &RemoveUserOperation{Email: e.entry.records[name].Email})
	if err != nil {
		return err
	}
	if err := e.client.alter(e.ctx, e.scope, e.state.conn, e.entry, operation); err != nil {
		return err
	}
	delete(e.entry.names, name)
	delete(e.entry.records, name)
	delete(e.entry.ids, key.Identity)
	e.state.size--
	return nil
}

func (c *Client) Count(ctx context.Context, scope domain.Scope) (int64, error) {
	state, err := c.inventory(ctx, scope.InstanceID)
	if err != nil {
		return 0, err
	}
	if _, err := state.selectInbound(scope.InboundTag, true); err != nil {
		return 0, err
	}
	var result GetInboundUsersCountResponse
	err = state.conn.Invoke(ctx, CountUsersMethod, &GetInboundUserRequest{Tag: scope.InboundTag}, &result,
		grpc.StaticMethod(), grpc.MaxCallRecvMsgSize(1024))
	if err := c.readResult(ctx, scope.InstanceID, state.conn, err); err != nil {
		return 0, err
	}
	if result.Count < 0 {
		return 0, domain.ErrUnavailable
	}
	return result.Count, nil
}

func (c *Client) alter(ctx context.Context, scope domain.Scope, conn *grpc.ClientConn, entry *inboundAccounts, operation *TypedMessage) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if !c.current(scope.InstanceID, conn) {
		return domain.ErrUnavailable
	}
	err := conn.Invoke(ctx, AlterInboundMethod, &AlterInboundRequest{Tag: scope.InboundTag, Operation: operation},
		&emptypb.Empty{}, grpc.StaticMethod(), grpc.MaxCallRecvMsgSize(1024))
	if err != nil || !c.current(scope.InstanceID, conn) {
		entry.uncertain = true
		return nativeError{kind: domain.ErrUnknownEffect, cause: err}
	}
	return nil
}

func pack(name string, value proto.Message) (*TypedMessage, error) {
	wire, err := proto.Marshal(value)
	if err != nil {
		return nil, nativeError{kind: domain.ErrUnavailable, cause: err}
	}
	return &TypedMessage{Type: name, Value: wire}, nil
}

func (c *Client) connection(id string) (*grpc.ClientConn, error) {
	conn, err := c.instances.NativeConnection(id)
	switch {
	case errors.Is(err, instancesdomain.ErrNotFound):
		return nil, domain.ErrInstanceMissing
	case err != nil:
		// Drop a cached inventory after observing its execution is no longer ready.
		if cached := c.cached.Load(); cached != nil && !c.current(id, cached.conn) {
			c.cached.CompareAndSwap(cached, nil)
		}
		return nil, nativeError{kind: domain.ErrUnavailable, cause: err}
	default:
		return conn, nil
	}
}

func (c *Client) current(id string, previous *grpc.ClientConn) bool {
	conn, err := c.instances.NativeConnection(id)
	return err == nil && conn == previous
}

func (c *Client) readResult(ctx context.Context, id string, conn *grpc.ClientConn, err error) error {
	if cause := ctx.Err(); cause != nil {
		return cause
	}
	if !c.current(id, conn) {
		return domain.ErrUnavailable
	}
	switch status.Code(err) {
	case codes.OK:
		return nil
	case codes.ResourceExhausted:
		return nativeError{kind: domain.ErrTooLarge, cause: err}
	default:
		return nativeError{kind: domain.ErrUnavailable, cause: err}
	}
}

// Keep native diagnostics available to error inspection without including them
// in text that could reach management clients or logs.
type nativeError struct{ kind, cause error }

func (err nativeError) Error() string       { return err.kind.Error() }
func (err nativeError) Is(other error) bool { return err.kind == other }
func (err nativeError) Unwrap() error       { return err.cause }
