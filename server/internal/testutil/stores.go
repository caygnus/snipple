package testutil

type Stores struct {
	Auth *InMemoryAuthRepository
}

func NewStores() *Stores {
	return &Stores{Auth: NewInMemoryAuthRepository()}
}
