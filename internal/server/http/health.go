package http

import (
	"github.com/PapilioVPN/node/internal/server"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/healthcheck"
)

func registerHealth(app *fiber.App, gate *server.Policy) {
	probe := healthcheck.New(healthcheck.Config{ResponseFormat: healthcheck.FormatJSON})
	app.Add([]string{fiber.MethodGet, fiber.MethodHead}, healthcheck.LivenessEndpoint, func(c fiber.Ctx) error {
		c.Set(fiber.HeaderCacheControl, "no-store")
		if gate != nil {
			state := c.RequestCtx().TLSConnectionState()
			if state == nil || !gate.Allows(state.VerifiedChains, server.HealthCheck) {
				return c.SendStatus(fiber.StatusForbidden)
			}
		}
		return probe(c)
	})
}
