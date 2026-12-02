package http

import (
	"context"
	"errors"

	"github.com/PapilioVPN/node/internal/engines/xray/stats/bridge"
	"github.com/PapilioVPN/node/internal/engines/xray/stats/domain"
	v1 "github.com/PapilioVPN/node/internal/host/bridge/grpc/proto/v1"
	"github.com/gofiber/fiber/v3"
	"google.golang.org/grpc/codes"
	"google.golang.org/protobuf/proto"
)

func Traffic(app *fiber.App, ctx context.Context, get func(context.Context, domain.TrafficRequest) ([]domain.Counter, error), permit func(fiber.Ctx, bool) bool) {
	app.Add([]string{fiber.MethodGet}, "/stats/", func(c fiber.Ctx) error {
		var in v1.StatRequest
		if err := proto.Unmarshal(c.BodyRaw(), &in); err != nil {
			if !permit(c, false) && !permit(c, true) {
				return c.SendStatus(fiber.StatusForbidden)
			}
			return trafficError(c, fiber.StatusBadRequest, "invalid traffic request")
		}
		if !permit(c, in.GetReset_()) {
			return c.SendStatus(fiber.StatusForbidden)
		}
		req, err := bridge.TrafficRequest(&in)
		if err != nil {
			return trafficError(c, fiber.StatusBadRequest, err.Error())
		}
		counters, err := get(ctx, req)
		if err != nil {
			code, message := bridge.TrafficStatus(err)
			httpCode := fiber.StatusInternalServerError
			switch code {
			case codes.InvalidArgument:
				httpCode = fiber.StatusBadRequest
			case codes.Unavailable:
				if !errors.Is(err, domain.ErrNoBackend) {
					httpCode = fiber.StatusServiceUnavailable
				}
			case codes.ResourceExhausted:
				httpCode = fiber.StatusTooManyRequests
			case codes.DeadlineExceeded:
				httpCode = fiber.StatusGatewayTimeout
			case codes.Unimplemented:
				httpCode = fiber.StatusNotImplemented
			case codes.Canceled:
				httpCode = 499
			}
			return trafficError(c, httpCode, message)
		}
		data, err := proto.Marshal(bridge.TrafficResponse(counters))
		if err != nil {
			return c.SendStatus(fiber.StatusInternalServerError)
		}
		c.Set(fiber.HeaderContentType, "application/x-protobuf")
		return c.Send(data)
	})
}

func trafficError(c fiber.Ctx, code int, message string) error {
	c.Set(fiber.HeaderContentType, "text/plain; charset=utf-8")
	c.Set("X-Content-Type-Options", "nosniff")
	return c.Status(code).SendString(message + "\n")
}
