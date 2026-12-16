package testutil

import (
	"context"
	"maps"
	"sync"

	"github.com/google/uuid"

	domain "github.com/omkar273/snipple/server/internal/domain/auth"
	ierr "github.com/omkar273/snipple/server/internal/errors"
)

type Store[K comparable, V any] struct {
	mu   sync.Mutex
	rows map[K]V
}

func NewStore[K comparable, V any]() *Store[K, V] {
	return &Store[K, V]{rows: map[K]V{}}
}

func (s *Store[K, V]) Get(key K) (V, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	row, ok := s.rows[key]

	return row, ok
}

func (s *Store[K, V]) Put(key K, row V) V {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.rows[key] = row

	return row
}

func (s *Store[K, V]) Delete(key K) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.rows, key)
}

func (s *Store[K, V]) All() map[K]V {
	s.mu.Lock()
	defer s.mu.Unlock()

	return maps.Clone(s.rows)
}

type InMemoryAuthRepository struct {
	users   *Store[uuid.UUID, domain.User]
	deleted *Store[uuid.UUID, struct{}]
}

func NewInMemoryAuthRepository() *InMemoryAuthRepository {
	return &InMemoryAuthRepository{users: NewStore[uuid.UUID, domain.User](), deleted: NewStore[uuid.UUID, struct{}]()}
}

func (r *InMemoryAuthRepository) EnsureUser(_ context.Context, user domain.User) (*domain.User, error) {
	if _, gone := r.deleted.Get(user.ID); gone {
		return nil, ierr.New(ierr.CodeAccountDeleted, "account deleted")
	}

	if stored, ok := r.users.Get(user.ID); ok {
		return &stored, nil
	}

	stored := r.users.Put(user.ID, user)

	return &stored, nil
}

func (r *InMemoryAuthRepository) DeleteAccount(userID uuid.UUID) {
	r.users.Delete(userID)
	r.deleted.Put(userID, struct{}{})
}

func (r *InMemoryAuthRepository) Users() map[uuid.UUID]domain.User { return r.users.All() }

type Stores struct {
	Auth *InMemoryAuthRepository
}

func NewStores() *Stores {
	return &Stores{Auth: NewInMemoryAuthRepository()}
}
