package http

import (
	"context"
	"errors"

	"github.com/PapilioVPN/node/internal/engines/xray/stats/bridge"
	"github.com/PapilioVPN/node/internal/engines/xray/stats/domain"
	"github.com/gofiber/fiber/v3"
	"google.golang.org/grpc/codes"
	"google.golang.org/protobuf/proto"
)

func Register(app *fiber.App, ctx context.Context, get func(context.Context) (domain.Stats, error), permit func(fiber.Ctx) bool) {
	app.Add([]string{fiber.MethodGet}, "/stats/backend", func(c fiber.Ctx) error {
		if !permit(c) {
			return c.SendStatus(fiber.StatusForbidden)
		}
		s, err := get(ctx)
		if err != nil {
			code, message := bridge.Status(err)
			httpCode := fiber.StatusInternalServerError
			switch code {
			case codes.Unavailable:
				if !errors.Is(err, domain.ErrNoBackend) {
					httpCode = fiber.StatusServiceUnavailable
				}
			case codes.DeadlineExceeded:
				httpCode = fiber.StatusGatewayTimeout
			case codes.Unimplemented:
				httpCode = fiber.StatusNotImplemented
			case codes.Canceled:
				httpCode = 499
			}
			c.Set(fiber.HeaderContentType, "text/plain; charset=utf-8")
			c.Set("X-Content-Type-Options", "nosniff")
			return c.Status(httpCode).SendString(message + "\n")
		}
		data, err := proto.Marshal(bridge.Response(s))
		if err != nil {
			return c.SendStatus(fiber.StatusInternalServerError)
		}
		c.Set(fiber.HeaderContentType, "application/x-protobuf")
		return c.Send(data)
	})
}
