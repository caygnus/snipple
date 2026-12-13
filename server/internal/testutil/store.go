package testutil

import (
	"maps"
	"sync"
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
