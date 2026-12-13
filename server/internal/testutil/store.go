// Package testutil has in-memory implementations of the domain repositories, so a service is
// tested by running the real service over a map instead of faking its inputs or the service itself.
package testutil

import (
	"maps"
	"sync"
)

// Store is a mutex-guarded map: the table behind an in-memory repository.
type Store[K comparable, V any] struct {
	mu   sync.Mutex
	rows map[K]V
}

// NewStore returns an empty store.
func NewStore[K comparable, V any]() *Store[K, V] {
	return &Store[K, V]{rows: map[K]V{}}
}

// Get returns the row at key.
func (s *Store[K, V]) Get(key K) (V, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	row, ok := s.rows[key]

	return row, ok
}

// Put stores row at key and returns it.
func (s *Store[K, V]) Put(key K, row V) V {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.rows[key] = row

	return row
}

// Delete removes the row at key.
func (s *Store[K, V]) Delete(key K) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.rows, key)
}

// All is a copy of every row, for assertions.
func (s *Store[K, V]) All() map[K]V {
	s.mu.Lock()
	defer s.mu.Unlock()

	return maps.Clone(s.rows)
}
