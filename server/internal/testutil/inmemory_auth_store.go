package testutil

import (
	"context"

	"github.com/google/uuid"

	domain "github.com/caygnus/snipple/server/internal/domain/auth"
	ierr "github.com/caygnus/snipple/server/internal/errors"
)

// InMemoryAuthRepository is domain/auth.Repository over a map.
type InMemoryAuthRepository struct {
	users   *Store[uuid.UUID, domain.User]
	deleted *Store[uuid.UUID, struct{}]
}

// NewInMemoryAuthRepository returns an empty repository.
func NewInMemoryAuthRepository() *InMemoryAuthRepository {
	return &InMemoryAuthRepository{users: NewStore[uuid.UUID, domain.User](), deleted: NewStore[uuid.UUID, struct{}]()}
}

// EnsureUser creates the user on first sight and returns the stored one; a deleted account is account_deleted,
// as the database answers when auth.users no longer has the row.
func (r *InMemoryAuthRepository) EnsureUser(_ context.Context, user domain.User) (domain.User, error) {
	if _, gone := r.deleted.Get(user.ID); gone {
		return domain.User{}, ierr.New(ierr.CodeAccountDeleted, "account deleted")
	}

	if stored, ok := r.users.Get(user.ID); ok {
		return stored, nil
	}

	return r.users.Put(user.ID, user), nil
}

// DeleteAccount removes the user and makes every later EnsureUser fail as a deleted account.
func (r *InMemoryAuthRepository) DeleteAccount(userID uuid.UUID) {
	r.users.Delete(userID)
	r.deleted.Put(userID, struct{}{})
}

// Users is every stored user, for assertions.
func (r *InMemoryAuthRepository) Users() map[uuid.UUID]domain.User { return r.users.All() }
