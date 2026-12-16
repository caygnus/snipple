package auth

import (
	"context"

	"github.com/google/uuid"
)

type User struct {
	ID    uuid.UUID
	Email string
}

type Repository interface {
	EnsureUser(ctx context.Context, user User) (*User, error)
}
