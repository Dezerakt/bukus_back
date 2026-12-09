package book

import (
	"bukus/internal/entity"
	"bukus/internal/usecase"
	"context"
	"fmt"
	"io"
)

// UseCase -.
type UseCase struct {
	repo    usecase.BookRepo
	storage usecase.BookStorage
}

// New -.
func New(r usecase.BookRepo, s usecase.BookStorage) *UseCase {
	return &UseCase{
		repo:    r,
		storage: s,
	}
}

// Store -.
func (obj *UseCase) Store(ctx context.Context, b entity.Book, fileSize int64, fileContent io.Reader) error {
	err := obj.repo.Store(ctx, b)
	if err != nil {
		return fmt.Errorf("%w", err)
	}

	err = obj.storage.Store(ctx, b.FileUUID, fileSize, fileContent)
	if err != nil {
		deleteErr := obj.Delete(ctx, b.ID)
		if deleteErr != nil {
			return fmt.Errorf("%w", err)
		}

		return err
	}

	return nil
}

// List -.
func (obj *UseCase) List(ctx context.Context) ([]entity.Book, error) {
	return obj.repo.List(ctx)
}

// GetByID -.
func (obj *UseCase) GetByID(ctx context.Context, id string) (entity.Book, error) {
	return obj.repo.GetByID(ctx, id)
}

// Update -.
func (obj *UseCase) Update(ctx context.Context, b entity.Book) error {
	return obj.repo.Update(ctx, b)
}

// Delete -.
func (obj *UseCase) Delete(ctx context.Context, id string) error {
	return obj.repo.Delete(ctx, id)
}
