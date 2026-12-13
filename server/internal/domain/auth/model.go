// Package auth holds the domain model of a signed-in user and the store the auth service needs.
package auth

import (
	"context"

	"github.com/google/uuid"
)

// User is the app's row for a Supabase auth user.
type User struct {
	ID    uuid.UUID
	Email string
}

// Repository is the store of users. Implementations return domain models, never generated rows.
type Repository interface {
	// EnsureUser creates the user's row on first sight and returns the stored user.
	// A user with no auth.users row (a deleted account) is ierr.CodeAccountDeleted.
	EnsureUser(ctx context.Context, user User) (User, error)
}
