package response

import "github.com/gofiber/fiber/v3"

// Error -.
type errorResponse struct {
	Error string `json:"error" example:"message"`
} // @name v1.Error

func Error(ctx fiber.Ctx, code int, msg string) error {
	return ctx.Status(code).JSON(commonResponse{
		RequestID: ctx.RequestID(),
		Body:      errorResponse{Error: msg},
	})
}
