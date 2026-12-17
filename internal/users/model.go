package users

import (
	"time"

	"github.com/google/uuid"
)

type user struct {
	ID           uuid.UUID
	Email        string
	PasswordHash string
	DisplayName  string
	Status       string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
