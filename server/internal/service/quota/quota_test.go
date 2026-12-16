package quota_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/analytics"
	"github.com/omkar273/snipple/server/internal/config"
	"github.com/omkar273/snipple/server/internal/domain/jobs"
	"github.com/omkar273/snipple/server/internal/repository"
	"github.com/omkar273/snipple/server/internal/service"
	"github.com/omkar273/snipple/server/internal/service/quota"
	"github.com/omkar273/snipple/server/internal/testdb"
	"github.com/omkar273/snipple/server/internal/types"
)

func TestMonthlyResetRequeues(t *testing.T) {
	env := testdb.New(t)
	user := env.NewUser(t)

	t.Cleanup(func() {
		clean := context.WithoutCancel(t.Context())
		_, _ = env.Owner.Exec(clean, "delete from river.river_job where args->>'user_id' = $1", user.ID.String())
		_, _ = env.Owner.Exec(clean, "delete from app.users where id = $1", user.ID)
	})

	rc, err := river.NewClient(riverpgxv5.New(env.Pool), &river.Config{Schema: "river"})
	require.NoError(t, err)

	repos := repository.NewParams(env.Pool)
	svc := quota.NewQuotaService(
		service.NewParams(&config.Configuration{}, zap.NewNop(), env.Pool, analytics.Nop()),
		repository.NewQuotaRepository(repos), repository.NewItemRepository(repos), repository.NewJobQueue(repos, rc),
	)

	for _, source := range []string{"app", "import"} {
		id := types.GenerateUIDWithPrefix(types.PrefixItem)
		_, err := env.Owner.Exec(t.Context(), `insert into app.items (id, user_id, url, canonical_url, platform, source, status, caption) values ($1, $2, 'https://x.test/a', $1, 'web', $3, 'over_quota', 'a caption')`, id, user.ID, source)
		require.NoError(t, err)
	}

	count := func(query string, args ...any) int {
		n, err := pgx.CollectExactlyOneRow(must(env.Owner.Query(t.Context(), query, args...)), pgx.RowTo[int])
		require.NoError(t, err)

		return n
	}

	quota.SetNow(svc, time.Date(2026, 12, 2, 0, 5, 0, 0, time.UTC))
	require.NoError(t, svc.MonthlyReset(t.Context()))
	require.Equal(t, 2, count("select count(*) from app.items where user_id = $1 and status = 'over_quota'", user.ID), "only the 1st resets")

	quota.SetNow(svc, time.Date(2027, 1, 1, 0, 5, 0, 0, time.UTC))
	require.NoError(t, svc.MonthlyReset(t.Context()))
	assert.Equal(t, 2, count("select count(*) from app.items where user_id = $1 and status = 'queued'", user.ID))
	assert.Equal(t, 2, count("select count(*) from river.river_job where kind = $1 and args->>'user_id' = $2", jobs.KindProcessItem, user.ID.String()))
}

func must(rows pgx.Rows, _ error) pgx.Rows { return rows } //nolint:ireturn // pgx returns its rows as an interface
