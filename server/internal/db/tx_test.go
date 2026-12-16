package db_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/omkar273/snipple/server/internal/db"
	"github.com/omkar273/snipple/server/internal/testdb"
	"github.com/omkar273/snipple/server/internal/types"
)

func TestWithTxJoinsAndRollsBackTogether(t *testing.T) {
	env := testdb.New(t)
	user := env.NewUser(t).ID
	ctx := types.WithUserID(t.Context(), user)
	errLater := errors.New("a later step failed")

	save := func(ctx context.Context) error {
		return db.WithUser(ctx, env.Pool, func(tx pgx.Tx) error {
			_, err := insertItem(ctx, tx, user)

			return err
		})
	}
	saved := func(ctx context.Context) (n int) {
		require.NoError(t, db.WithUser(ctx, env.Pool, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, "select count(*) from app.items").Scan(&n)
		}))

		return n
	}

	err := db.WithTx(ctx, env.Pool, func(ctx context.Context) error {
		require.NoError(t, save(ctx))
		require.NoError(t, save(ctx))
		assert.Equal(t, 2, saved(ctx))

		return errLater
	})
	require.ErrorIs(t, err, errLater)
	assert.Zero(t, saved(ctx))

	require.NoError(t, db.WithTx(ctx, env.Pool, save))
	assert.Equal(t, 1, saved(ctx))
}

func TestWithTxRefusesAnotherUserAndSystemWork(t *testing.T) {
	env := testdb.New(t)
	ctx := types.WithUserID(t.Context(), env.NewUser(t).ID)
	never := func(pgx.Tx) error {
		t.Error("the refused work ran")

		return nil
	}

	err := db.WithTx(ctx, env.Pool, func(ctx context.Context) error {
		require.ErrorIs(t, db.WithUser(types.WithUserID(ctx, uuid.New()), env.Pool, never), db.ErrOtherUser)
		require.ErrorIs(t, db.WithSystem(ctx, env.Pool, never), db.ErrInUserTx)

		return nil
	})
	require.NoError(t, err)
}
