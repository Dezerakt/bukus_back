package entity

import (
	"time"

	"github.com/google/uuid"
)

type Book struct {
	ID          string
	FileUUID    uuid.UUID
	Name        string
	UserID      string
	CurrentPage int
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
