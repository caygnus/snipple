package testutil

import (
	"context"

	"github.com/google/uuid"

	domain "github.com/omkar273/snipple/server/internal/domain/auth"
	ierr "github.com/omkar273/snipple/server/internal/errors"
)

type InMemoryAuthRepository struct {
	users   *Store[uuid.UUID, domain.User]
	deleted *Store[uuid.UUID, struct{}]
}

func NewInMemoryAuthRepository() *InMemoryAuthRepository {
	return &InMemoryAuthRepository{users: NewStore[uuid.UUID, domain.User](), deleted: NewStore[uuid.UUID, struct{}]()}
}

func (r *InMemoryAuthRepository) EnsureUser(_ context.Context, user domain.User) (domain.User, error) {
	if _, gone := r.deleted.Get(user.ID); gone {
		return domain.User{}, ierr.New(ierr.CodeAccountDeleted, "account deleted")
	}

	if stored, ok := r.users.Get(user.ID); ok {
		return stored, nil
	}

	return r.users.Put(user.ID, user), nil
}

func (r *InMemoryAuthRepository) DeleteAccount(userID uuid.UUID) {
	r.users.Delete(userID)
	r.deleted.Put(userID, struct{}{})
}

func (r *InMemoryAuthRepository) Users() map[uuid.UUID]domain.User { return r.users.All() }
