package account

import (
	"context"

	"github.com/google/uuid"
)

type Account struct {
	ID             uuid.UUID
	Email          string
	Timezone       string
	DigestEnabled  bool
	DigestDay      int
	DigestHour     int
	TelegramLinked bool
	ShareUsageData bool
	AutoFile       bool
}

type Settings struct {
	Timezone       *string
	DigestEnabled  *bool
	DigestDay      *int
	DigestHour     *int
	ShareUsageData *bool
	AutoFile       *bool
}

type MediaOwners struct {
	ItemIDs   []string
	ImportIDs []string
}

type Repository interface {
	Get(ctx context.Context) (*Account, error)
	Update(ctx context.Context, s Settings) (*Account, error)
	MediaOwners(ctx context.Context) (*MediaOwners, error)
}
