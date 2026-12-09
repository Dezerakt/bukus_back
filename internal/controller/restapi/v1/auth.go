package v1

import (
	"bukus/internal/controller/restapi/v1/request"
	"bukus/internal/controller/restapi/v1/response"
	"bukus/internal/usecase/auth"
	"errors"
	"net/http"

	"github.com/gofiber/fiber/v3"
)

func (obj *V1) register(ctx fiber.Ctx) error {
	var body request.Register

	if err := ctx.Bind().Body(&body); err != nil {
		obj.l.Error(err, "restapi - v1 - register - bind")
		return response.Error(ctx, http.StatusBadRequest, "invalid request body")
	}

	if err := obj.v.Struct(body); err != nil {
		return response.Error(ctx, http.StatusBadRequest, "validation failed: "+err.Error())
	}

	err := obj.authUC.Register(ctx.RequestCtx(), body.Email, body.Password)
	if err != nil {
		if errors.Is(err, auth.ErrUserAlreadyExists) {
			return response.Error(ctx, http.StatusConflict, "user already exists")
		}

		obj.l.Error(err, "restapi - v1 - register")
		return response.Error(ctx, http.StatusInternalServerError, "failed to register")
	}

	return response.Result(ctx, nil)
}

func (obj *V1) login(ctx fiber.Ctx) error {
	var body request.Login

	if err := ctx.Bind().Body(&body); err != nil {
		obj.l.Error(err, "restapi - v1 - login - bind")
		return response.Error(ctx, http.StatusBadRequest, "invalid request body")
	}

	if err := obj.v.Struct(body); err != nil {
		return response.Error(ctx, http.StatusBadRequest, "validation failed: "+err.Error())
	}

	accessToken, refreshToken, err := obj.authUC.Login(ctx.RequestCtx(), body.Email, body.Password)
	if err != nil {
		if errors.Is(err, auth.ErrInvalidCredentials) {
			return response.Error(ctx, http.StatusUnauthorized, "invalid email or password")
		}

		obj.l.Error(err, "restapi - v1 - login")
		return response.Error(ctx, http.StatusInternalServerError, "failed to login")
	}

	return response.Result(ctx, response.Tokens{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	})
}

func (obj *V1) refresh(ctx fiber.Ctx) error {
	var body request.Refresh

	if err := ctx.Bind().Body(&body); err != nil {
		obj.l.Error(err, "restapi - v1 - refresh - bind")
		return response.Error(ctx, http.StatusBadRequest, "invalid request body")
	}

	if err := obj.v.Struct(body); err != nil {
		return response.Error(ctx, http.StatusBadRequest, "validation failed: "+err.Error())
	}

	accessToken, refreshToken, err := obj.authUC.Refresh(ctx.RequestCtx(), body.RefreshToken)
	if err != nil {
		if errors.Is(err, auth.ErrInvalidToken) {
			return response.Error(ctx, http.StatusUnauthorized, "invalid refresh token")
		}

		obj.l.Error(err, "restapi - v1 - refresh")
		return response.Error(ctx, http.StatusInternalServerError, "failed to refresh token")
	}

	return response.Result(ctx, response.Tokens{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	})
}
