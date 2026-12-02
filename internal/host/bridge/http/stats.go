package http

import (
	"context"
	"errors"

	"github.com/PapilioVPN/node/internal/host/bridge"
	"github.com/PapilioVPN/node/internal/host/domain"
	"github.com/gofiber/fiber/v3"
	"google.golang.org/protobuf/proto"
)

// Register exposes the PasarGuard HTTP system stats contract.
func Register(app *fiber.App, ctx context.Context, get func(context.Context) (domain.Stats, error), permit func(fiber.Ctx) bool) {
	app.Add([]string{fiber.MethodGet}, "/stats/system", func(c fiber.Ctx) error {
		if !permit(c) {
			return c.SendStatus(fiber.StatusForbidden)
		}
		stats, err := get(ctx)
		switch {
		case errors.Is(err, domain.ErrNoBackend):
			return fail(c, fiber.StatusInternalServerError, domain.ErrNoBackend.Error())
		case errors.Is(err, domain.ErrBackendStopped):
			return fail(c, fiber.StatusServiceUnavailable, domain.ErrBackendStopped.Error())
		case err != nil:
			return fail(c, fiber.StatusInternalServerError, "read system stats")
		}

		data, err := proto.Marshal(bridge.Response(stats))
		if err != nil {
			return fail(c, fiber.StatusInternalServerError, "encode system stats")
		}
		c.Set(fiber.HeaderContentType, "application/x-protobuf")
		return c.Send(data)
	})
}

func fail(c fiber.Ctx, code int, message string) error {
	c.Set(fiber.HeaderContentType, "text/plain; charset=utf-8")
	c.Set("X-Content-Type-Options", "nosniff")
	return c.Status(code).SendString(message + "\n")
}
