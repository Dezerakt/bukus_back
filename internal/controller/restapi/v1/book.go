package v1

import (
	"bukus/internal/controller/restapi/v1/request"
	"bukus/internal/controller/restapi/v1/response"
	"bukus/internal/entity"
	"net/http"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

func (obj *V1) store(ctx fiber.Ctx) error {
	var body request.StoreBook

	if err := ctx.Bind().Body(&body); err != nil {
		obj.l.Error(err, "restapi - v1 - store - bind")
		return response.Error(ctx, http.StatusBadRequest, "invalid request body")
	}

	if err := obj.v.Struct(body); err != nil {
		return response.Error(ctx, http.StatusBadRequest, "validation failed: "+err.Error())
	}

	file, err := ctx.FormFile("file")
	if err != nil {
		return response.Error(ctx, http.StatusBadRequest, "invalid request body")
	}

	if file.Size == 0 {
		return response.Error(ctx, http.StatusBadRequest, "file size is zero")
	}

	fileContent, err := file.Open()
	if err != nil {
		return response.Error(ctx, http.StatusBadRequest, "invalid request body")
	}
	defer fileContent.Close()

	book := entity.Book{
		Name:     body.Name,
		FileUUID: uuid.New(),
	}

	if err = obj.bookUC.Store(ctx.Context(), book, file.Size, fileContent); err != nil {
		obj.l.Error(err, "restapi - v1 - store")
		return response.Error(ctx, http.StatusInternalServerError, "failed to store book")
	}

	return response.Result(ctx, nil)
}

func (obj *V1) list(ctx fiber.Ctx) error {
	books, err := obj.bookUC.List(ctx.RequestCtx())
	if err != nil {
		obj.l.Error(err, "restapi - v1 - list")
		return response.Error(ctx, http.StatusInternalServerError, "failed to list books")
	}

	resp := make([]response.Book, 0, len(books))
	for _, b := range books {
		resp = append(resp, toBookResponse(b))
	}

	return response.Result(ctx, resp)
}

func (obj *V1) getByID(ctx fiber.Ctx) error {
	id := ctx.Params("id")
	if id == "" {
		return response.Error(ctx, http.StatusBadRequest, "id is required")
	}

	book, err := obj.bookUC.GetByID(ctx.RequestCtx(), id)
	if err != nil {
		obj.l.Error(err, "restapi - v1 - getByID")
		return response.Error(ctx, http.StatusNotFound, "book not found")
	}

	return response.Result(ctx, toBookResponse(book))
}

func (obj *V1) update(ctx fiber.Ctx) error {
	id := ctx.Params("id")
	if id == "" {
		return response.Error(ctx, http.StatusBadRequest, "id is required")
	}

	var body request.UpdateBook
	if err := ctx.Bind().Body(&body); err != nil {
		obj.l.Error(err, "restapi - v1 - update - bind")
		return response.Error(ctx, http.StatusBadRequest, "invalid request body")
	}

	if err := obj.v.Struct(body); err != nil {
		return response.Error(ctx, http.StatusBadRequest, "validation failed: "+err.Error())
	}

	book := entity.Book{
		ID:   id,
		Name: body.Name,
	}

	if err := obj.bookUC.Update(ctx.RequestCtx(), book); err != nil {
		obj.l.Error(err, "restapi - v1 - update")
		return response.Error(ctx, http.StatusInternalServerError, "failed to update book")
	}

	return response.Result(ctx, nil)
}

func (obj *V1) delete(ctx fiber.Ctx) error {
	id := ctx.Params("id")
	if id == "" {
		return response.Error(ctx, http.StatusBadRequest, "id is required")
	}

	if err := obj.bookUC.Delete(ctx.RequestCtx(), id); err != nil {
		obj.l.Error(err, "restapi - v1 - delete")
		return response.Error(ctx, http.StatusInternalServerError, "failed to delete book")
	}

	return response.Result(ctx, nil)
}

func toBookResponse(b entity.Book) response.Book {
	return response.Book{
		ID:        b.ID,
		Name:      b.Name,
		UserID:    b.UserID,
		CreatedAt: b.CreatedAt,
		UpdatedAt: b.UpdatedAt,
	}
}
