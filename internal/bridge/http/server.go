// Package http owns the Node HTTP listener and its local liveness route.
package http

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/healthcheck"
)

// Serve runs HTTP on the validated address until the context is canceled.
func Serve(ctx context.Context, address netip.AddrPort) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	listener, err := net.ListenTCP("tcp", net.TCPAddrFromAddrPort(address))
	if err != nil {
		return fmt.Errorf("listen HTTP: %w", err)
	}
	return serve(ctx, listener)
}

func serve(ctx context.Context, listener net.Listener) error {
	defer listener.Close()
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
		return probe(c)
	})

	var shutdownErr error
	app.Hooks().OnPostShutdown(func(err error) error {
		shutdownErr = err
		return nil
	})
	// Listener joins its context-driven shutdown before returning.
	err := app.Listener(listener, fiber.ListenConfig{
		GracefulContext:       ctx,
		ShutdownTimeout:       2 * time.Second,
		DisableStartupMessage: true,
	})
	return errors.Join(err, shutdownErr)
}
