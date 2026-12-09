package response

import (
	"net/http"

	"github.com/gofiber/fiber/v3"
)

type commonResponse struct {
	RequestID string      `json:"request_id"`
	Body      interface{} `json:"body"`
}

func Result(ctx fiber.Ctx, data interface{}) error {
	if data == nil {
		data = "ok"
	}

	return ctx.Status(http.StatusOK).JSON(commonResponse{
		RequestID: ctx.RequestID(),
		Body:      data,
	})
}
