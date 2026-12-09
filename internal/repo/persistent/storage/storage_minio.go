package storage

import (
	minioPkg "bukus/pkg/minio"
	"context"
	"fmt"
	"io"
	"log"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
)

type Repo struct {
	*minioPkg.Minio

	FilePath    string
	ContentType string
}

// New -.
func New(minio *minioPkg.Minio) *Repo {
	return &Repo{
		Minio:       minio,
		FilePath:    "/storage/books/",
		ContentType: "application/pdf",
	}
}

func (obj *Repo) Store(ctx context.Context, fileUUID uuid.UUID, fileSize int64, fileContent io.Reader) error {
	if fileUUID.String() == "" {
		return fmt.Errorf("file uuid is empty")
	}

	if err := uuid.Validate(fileUUID.String()); err != nil {
		return fmt.Errorf("invalid file uuid: %w", err)
	}

	if fileContent == nil {
		return fmt.Errorf("file is empty")
	}

	_, err := obj.Client.PutObject(ctx, obj.BucketName, fileUUID.String(), fileContent, fileSize, minio.PutObjectOptions{
		ContentType: obj.ContentType,
	})
	if err != nil {
		return fmt.Errorf("put object: %w", err)
	}

	log.Printf("Successfully uploaded file %s to bucket %s", fileUUID.String(), obj.BucketName)

	return nil
}
