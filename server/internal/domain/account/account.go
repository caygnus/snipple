package account

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type Usage struct {
	Saves        int
	AudioSeconds int
	Asks         int
	AITokens     int64
}

type Limits struct {
	Saves        int64
	AudioSeconds int64
	Asks         int64
}

type Account struct {
	ID             uuid.UUID
	Email          string
	Timezone       string
	DigestEnabled  bool
	DigestDay      int
	DigestHour     int
	Plan           string
	TelegramLinked bool
	ShareUsageData bool
	AutoFile       bool
	Month          string
	Usage          Usage
	Limits         Limits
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
	Get(ctx context.Context, month time.Time) (*Account, error)
	Update(ctx context.Context, month time.Time, s Settings) (*Account, error)
	MediaOwners(ctx context.Context) (*MediaOwners, error)
}
