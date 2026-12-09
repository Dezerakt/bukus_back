package minioPkg

import (
	"bukus/config"
	"log"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type Minio struct {
	*minio.Client

	BucketName string
}

// New -.
func New(cfg config.Minio, opts ...Option) (*Minio, error) {
	client, err := minio.New(cfg.Endpoint, &minio.Options{
		Creds: credentials.NewStaticV4(cfg.AccessKeyID, cfg.SecretAccessKey, ""),
	})
	if err != nil {
		log.Fatal(err)
	}

	return &Minio{
		BucketName: cfg.BucketName,
		Client:     client,
	}, nil
}
