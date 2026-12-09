package middleware

import (
	"bukus/internal/controller/restapi/v1/response"
	"net/http"

	"github.com/gofiber/fiber/v3"
)

const (
	requestIDHeader = "X-Request-ID"
)

func SessionCreation() fiber.Handler {
	return func(ctx fiber.Ctx) error {
		requestID := ctx.Get(requestIDHeader)
		if requestID == "" {
			return response.Error(ctx, http.StatusInternalServerError, "request id is empty")
		}

		ctx.Locals("requestID", requestID)

		return ctx.Next()
	}
}
