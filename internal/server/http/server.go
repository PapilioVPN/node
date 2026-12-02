// Package http owns the Node HTTP listener and its transport liveness probe.
package http

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"time"

	"github.com/PapilioVPN/node/internal/server"
	"github.com/gofiber/fiber/v3"
)

// Serve runs HTTP on the validated address until the context is canceled.
func Serve(ctx context.Context, address netip.AddrPort, timeout time.Duration, security *tls.Config, policy server.Policy, register func(*fiber.App)) error {
	if ctx.Err() != nil {
		return nil
	}
	listener, err := net.ListenTCP("tcp", net.TCPAddrFromAddrPort(address))
	if err != nil {
		return fmt.Errorf("listen HTTP: %w", err)
	}
	var gate *server.Policy
	if security != nil {
		gate = &policy
	}
	app := newApp(gate)
	if register != nil {
		register(app)
	}
	return serve(ctx, listener, app, timeout, security)
}

func newApp(gate *server.Policy) *fiber.App {
	app := fiber.New(fiber.Config{
		BodyLimit:    1024,
		Concurrency:  128,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
		IdleTimeout:  30 * time.Second,
	})
	registerHealth(app, gate)
	return app
}

func serve(ctx context.Context, listener net.Listener, app *fiber.App, timeout time.Duration, security *tls.Config) error {
	if security != nil {
		https := security.Clone()
		https.NextProtos = []string{"http/1.1"}
		listener = tls.NewListener(listener, https)
	}
	defer listener.Close()
	conns := connections{live: make(map[net.Conn]struct{})}
	app.Server().ConnState = conns.update
	var shutdownErr error
	app.Hooks().OnPostShutdown(func(err error) error {
		if err != nil {
			shutdownErr = errors.Join(fmt.Errorf("drain HTTP: %w", err), conns.close())
		}
		return nil
	})
	// Listener joins its context-driven shutdown before returning.
	err := app.Listener(listener, fiber.ListenConfig{
		GracefulContext:       ctx,
		ShutdownTimeout:       timeout,
		DisableStartupMessage: true,
	})
	if err != nil {
		return errors.Join(fmt.Errorf("serve HTTP: %w", err), shutdownErr, conns.close())
	}
	return shutdownErr
}

// Allows checks the operation against the verified TLS peer.
func Allows(c fiber.Ctx, policy server.Policy, op server.Operation) bool {
	state := c.RequestCtx().TLSConnectionState()
	return state != nil && policy.Allows(state.VerifiedChains, op)
}
