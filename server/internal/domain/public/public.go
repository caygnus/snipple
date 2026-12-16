package public

import "context"

type Item struct {
	Title   string
	Summary string
	Note    string
	URL     string
}

type Page struct {
	Name  string
	Items []Item
}

type Repository interface {
	PageAllUsers(ctx context.Context, slug string) (*Page, error)
}
