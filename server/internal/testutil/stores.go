package testutil

// Stores is every in-memory repository; a service under test is built from them, and a test reads them to assert.
// A lane adds its repository here as it adds the domain interface.
type Stores struct {
	Auth *InMemoryAuthRepository
}

// NewStores returns a fresh, empty set of stores.
func NewStores() *Stores {
	return &Stores{Auth: NewInMemoryAuthRepository()}
}
