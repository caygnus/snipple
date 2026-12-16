package items_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/omkar273/snipple/server/internal/db"
	domain "github.com/omkar273/snipple/server/internal/domain/items"
	ierr "github.com/omkar273/snipple/server/internal/errors"
	repo "github.com/omkar273/snipple/server/internal/repository/postgres/items"
	"github.com/omkar273/snipple/server/internal/testdb"
	"github.com/omkar273/snipple/server/internal/types"
)

type library struct {
	env    *testdb.Env
	ctx    context.Context
	names  map[string]string
	folder string
}

func newLibrary(t *testing.T) library {
	t.Helper()

	env := testdb.New(t)
	l := library{env: env, ctx: types.WithUserID(t.Context(), env.NewUser(t).ID), names: map[string]string{}, folder: types.GenerateUIDWithPrefix(types.PrefixFolder)}

	l.insert(t, types.UserID(l.ctx), "reel", "instagram", "Asha", "{pasta}", "ready", "2026-01-01", "active")
	l.insert(t, types.UserID(l.ctx), "video", "youtube", "Ravi", "{pasta,travel}", "failed", "2026-02-01", "active")
	l.insert(t, types.UserID(l.ctx), "tied", "youtube", "Asha", "{}", "ready", "2026-02-01", "active")
	l.insert(t, types.UserID(l.ctx), "archived", "youtube", "Asha", "{pasta}", "ready", "2026-02-01", "archived")
	l.insert(t, env.NewUser(t).ID, "stranger", "youtube", "Asha", "{pasta}", "ready", "2026-02-01", "active")

	l.exec(t, "insert into app.collections (id, user_id, name) values ($1, $2, 'f')", l.folder, types.UserID(l.ctx))
	l.exec(t, "insert into app.collection_items (collection_id, item_id, user_id) values ($1, $2, $3)", l.folder, l.id("reel"), types.UserID(l.ctx))
	l.exec(t, "insert into app.collection_items (collection_id, item_id, user_id, record_status) values ($1, $2, $3, 'archived')", l.folder, l.id("tied"), types.UserID(l.ctx))
	l.exec(t, "update app.items set opened_at = now() where id = $1", l.id("video"))

	return l
}

func (l library) exec(t *testing.T, sql string, args ...any) {
	t.Helper()

	_, err := l.env.Owner.Exec(t.Context(), sql, args...)
	require.NoError(t, err)
}

func (l library) insert(t *testing.T, user uuid.UUID, name, platform, author, tags, status, savedAt, recordStatus string) {
	t.Helper()

	id := types.GenerateUIDWithPrefix(types.PrefixItem)
	l.names[id] = name
	l.exec(t, `insert into app.items (id, user_id, url, canonical_url, platform, source, author_name, author_handle, tags, status, saved_at, record_status)
		values ($1, $2, 'https://x.test/a', $1, $3, 'app', $4, lower($4) || '.posts', $5::text[], $6, $7::timestamptz, $8)`,
		id, user, platform, author, tags, status, savedAt, recordStatus)
}

func (l library) id(name string) string {
	id, _ := lo.FindKey(l.names, name)

	return id
}

func (l library) page(t *testing.T, f domain.ListFilter) (page *types.Page[string], err error) {
	t.Helper()

	err = db.WithTx(l.ctx, l.env.Pool, func(tx pgx.Tx) (err error) {
		page, err = repo.IDs(l.ctx, tx, f)

		return err
	})

	return page, err
}

func (l library) list(t *testing.T, f domain.ListFilter) []string {
	t.Helper()

	page, err := l.page(t, f)
	require.NoError(t, err)

	return lo.Map(page.Items, func(id string, _ int) string { return l.names[id] })
}

func (l library) count(t *testing.T, f domain.ListFilter) int {
	t.Helper()

	n, err := db.WithTxReturning(l.ctx, l.env.Pool, func(pgx.Tx) (int, error) { return repo.New(l.env.Pool).Count(l.ctx, f) })
	require.NoError(t, err)

	return n
}

func TestListFilters(t *testing.T) {
	l := newLibrary(t)
	day := func(d int) *time.Time { return new(time.Date(2026, 1, d, 0, 0, 0, 0, time.UTC)) }

	cases := map[string]struct {
		filter domain.ListFilter
		want   []string
	}{
		"none":           {domain.ListFilter{}, []string{"reel", "video", "tied"}},
		"platform":       {domain.ListFilter{Platforms: []string{"instagram", "tiktok"}}, []string{"reel"}},
		"author name":    {domain.ListFilter{Author: "asha"}, []string{"reel", "tied"}},
		"author handle":  {domain.ListFilter{Author: "@Ravi.posts"}, []string{"video"}},
		"tag":            {domain.ListFilter{Tag: "pasta"}, []string{"reel", "video"}},
		"folder":         {domain.ListFilter{CollectionID: l.folder}, []string{"reel"}},
		"from":           {domain.ListFilter{From: day(2)}, []string{"video", "tied"}},
		"to":             {domain.ListFilter{To: day(2)}, []string{"reel"}},
		"status":         {domain.ListFilter{Statuses: []string{"failed"}}, []string{"video"}},
		"opened":         {domain.ListFilter{OpenState: domain.Opened}, []string{"video"}},
		"unopened":       {domain.ListFilter{OpenState: domain.Unopened}, []string{"reel", "tied"}},
		"ids":            {domain.ListFilter{IDs: []string{l.id("video"), l.id("stranger"), l.id("archived")}}, []string{"video"}},
		"no ids":         {domain.ListFilter{IDs: []string{}}, []string{}},
		"author and tag": {domain.ListFilter{Author: "asha", Tag: "pasta"}, []string{"reel"}},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			assert.ElementsMatch(t, c.want, l.list(t, c.filter))
			assert.Equal(t, len(c.want), l.count(t, c.filter))
		})
	}
}

func TestListPagesWithoutGapsOrRepeats(t *testing.T) {
	l := newLibrary(t)

	advance := map[string]func(f *domain.ListFilter, page *types.Page[string]){
		"cursor": func(f *domain.ListFilter, page *types.Page[string]) { f.Cursor = page.NextCursor },
		"offset": func(f *domain.ListFilter, page *types.Page[string]) { f.Offset += len(page.Items) },
	}

	for name, next := range advance {
		for _, sort := range []types.SortOrder{types.SortNewest, types.SortOldest} {
			all, err := l.page(t, domain.ListFilter{SortOrder: sort})
			require.NoError(t, err)
			require.Len(t, all.Items, 3)
			assert.False(t, all.HasMore)
			assert.Equal(t, sort == types.SortOldest, l.names[all.Items[0]] == "reel")

			f, walked, more := domain.ListFilter{SortOrder: sort, Limit: 1}, []string{}, true
			for more && len(walked) < 5 {
				page, err := l.page(t, f)
				require.NoError(t, err)

				walked, more = append(walked, page.Items...), page.HasMore
				next(&f, page)
			}

			assert.Equal(t, all.Items, walked, name)
		}
	}
}

func TestListRefusesABadPage(t *testing.T) {
	l := newLibrary(t)

	_, err := l.page(t, domain.ListFilter{Cursor: "nonsense"})
	assert.True(t, ierr.Is(err, ierr.CodeBadCursor))

	first, err := l.page(t, domain.ListFilter{Limit: 1})
	require.NoError(t, err)

	_, err = l.page(t, domain.ListFilter{Cursor: first.NextCursor, Offset: 1})
	assert.True(t, ierr.Is(err, ierr.CodeBadRequest))
}
