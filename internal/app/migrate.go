package app

import (
	"bukus/config"
	minioPkg "bukus/pkg/minio"
	"context"
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/golang-migrate/migrate/v4"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/minio/minio-go/v7"

	// Migrate tools.
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

const _defaultMigrationsPath = "file://migrations"

// Migrate runs database migrations.
func Migrate(cfg *config.Config) {
	log.Println("Running migrations...")

	pool, err := pgxpool.New(context.Background(), cfg.PG.URL)
	if err != nil {
		log.Fatalf("main - %s - pgxpool.New: %v", os.Args[1], err)
	}
	defer pool.Close()

	migratePostgres(pool)

	migrateMinio(cfg.Minio)

	fmt.Println()
}

func migrateMinio(cfg config.Minio) {
	var (
		ctx = context.Background()
	)

	client, err := minioPkg.New(cfg)
	if err != nil {
		log.Fatalf("migrate - minio.New: %v", err)
	}

	exists, err := client.BucketExists(ctx, cfg.BucketName)
	if err != nil {
		log.Fatalf("migrate - client.BucketExists: %v", err)
	}

	if !exists {
		err := client.MakeBucket(ctx, cfg.BucketName, minio.MakeBucketOptions{Region: "us-east-1"})
		if err != nil {
			log.Fatalf("migrate - client.MakeBucket: %v", err)
		}
	}
}

func migratePostgres(pool *pgxpool.Pool) {
	connStr := pool.Config().ConnConfig.ConnString()

	m, err := migrate.New(_defaultMigrationsPath, connStr)
	if err != nil {
		log.Fatalf("migrate - New: %v", err)
	}

	err = m.Up()
	if err != nil && !errors.Is(err, migrate.ErrNoChange) {
		log.Fatalf("migrate - Up: %v", err)
	}

	if errors.Is(err, migrate.ErrNoChange) {
		log.Println("No migrations to apply")
	} else {
		log.Println("Migrations applied successfully")
	}

	srcErr, dbErr := m.Close()
	if srcErr != nil {
		log.Printf("migrate - Close source: %v", srcErr)
	}
	if dbErr != nil {
		log.Printf("migrate - Close database: %v", dbErr)
	}
}
