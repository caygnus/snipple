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
	// A user with no auth.users row (a deleted account) is ierr.CodeAccountDeleted.
	EnsureUser(ctx context.Context, user User) (User, error)
}
