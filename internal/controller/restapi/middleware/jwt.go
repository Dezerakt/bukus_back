package middleware

import (
	"bukus/config"
	"bukus/internal/controller/restapi/v1/response"
	"bukus/pkg/jwt"
	"bukus/pkg/logger"
	"fmt"
	"net/http"
	"strings"

	"github.com/gofiber/fiber/v3"
)

// JWTMiddleware validates the access token from the Authorization header.
func JWTMiddleware(jwtManager *jwt.Manager, l logger.Interface) fiber.Handler {
	return func(ctx fiber.Ctx) error {
		if config.IsDebug() {
			return ctx.Next()
		}

		authHeader := ctx.Get("Authorization")
		if authHeader == "" {
			return response.Error(ctx, http.StatusUnauthorized, "missing authorization header")
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			return fmt.Errorf("missing authorization header")
		}

		userID, err := jwtManager.ParseToken(parts[1])
		if err != nil {
			l.Error(err, "restapi - v1 - JWTMiddleware - ParseToken")
			return response.Error(ctx, http.StatusUnauthorized, "invalid access token")
		}

		ctx.Locals("userID", userID)

		return ctx.Next()
	}
}
