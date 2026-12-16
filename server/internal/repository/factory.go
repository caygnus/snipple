package repository

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/omkar273/snipple/server/internal/domain/account"
	"github.com/omkar273/snipple/server/internal/domain/auth"
	"github.com/omkar273/snipple/server/internal/domain/collections"
	"github.com/omkar273/snipple/server/internal/domain/export"
	"github.com/omkar273/snipple/server/internal/domain/public"
	accountpostgres "github.com/omkar273/snipple/server/internal/repository/postgres/account"
	authpostgres "github.com/omkar273/snipple/server/internal/repository/postgres/auth"
	collectionspostgres "github.com/omkar273/snipple/server/internal/repository/postgres/collections"
	exportpostgres "github.com/omkar273/snipple/server/internal/repository/postgres/export"
	publicpostgres "github.com/omkar273/snipple/server/internal/repository/postgres/public"
)

type Params struct {
	Pool *pgxpool.Pool
}

func NewParams(pool *pgxpool.Pool) Params { return Params{Pool: pool} }

func NewAccountRepository(p Params) account.Repository { return accountpostgres.New(p.Pool) }

func NewAuthRepository(p Params) auth.Repository { return authpostgres.New(p.Pool) }

func NewCollectionRepository(p Params) collections.Repository { return collectionspostgres.New(p.Pool) }

func NewExportRepository(p Params) export.Repository { return exportpostgres.New(p.Pool) }

func NewPublicRepository(p Params) public.Repository { return publicpostgres.New(p.Pool) }
