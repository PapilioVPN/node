// Package http owns the Node HTTP listener and its local liveness route.
package http

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"time"

	"github.com/PapilioVPN/node/internal/access"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/healthcheck"
)

// Serve runs HTTP on the validated address until the context is canceled.
func Serve(ctx context.Context, address netip.AddrPort, timeout time.Duration, security *tls.Config, policy access.Policy) error {
	if ctx.Err() != nil {
		return nil
	}
	listener, err := net.ListenTCP("tcp", net.TCPAddrFromAddrPort(address))
	if err != nil {
		return fmt.Errorf("listen HTTP: %w", err)
	}
	var gate *access.Policy
	if security != nil {
		gate = &policy
	}
	return serve(ctx, listener, newApp(gate), timeout, security)
}

func newApp(gate *access.Policy) *fiber.App {
	app := fiber.New(fiber.Config{
		BodyLimit:    1024,
		Concurrency:  128,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
		IdleTimeout:  30 * time.Second,
	})
	probe := healthcheck.New(healthcheck.Config{ResponseFormat: healthcheck.FormatJSON})
	app.Add([]string{fiber.MethodGet, fiber.MethodHead}, healthcheck.LivenessEndpoint, func(c fiber.Ctx) error {
		c.Set(fiber.HeaderCacheControl, "no-store")
		if gate != nil {
			state := c.RequestCtx().TLSConnectionState()
			if state == nil || !gate.Allows(state.VerifiedChains, access.HealthCheck) {
				return c.SendStatus(fiber.StatusForbidden)
			}
		}
		return probe(c)
	})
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
