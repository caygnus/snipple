package db_test

import (
	"context"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/omkar273/snipple/server/internal/db"
	"github.com/omkar273/snipple/server/internal/testdb"
	"github.com/omkar273/snipple/server/internal/types"
)

const (
	activeText = "'active'::text"
	usersTable = "users"
)

func globalTables() []string {
	return []string{"ai_spend", "payment_events", "fetch_pacing", "goose_db_version"}
}

func softDeleteSet() []string {
	return []string{"collection_items", "collections", "devices", "imports", "items", "reminders"}
}

func publicViewCols() []string {
	return []string{"slug", "collection_name", "title", "summary", "note", "url", "added_at"}
}

func metadataPred() *regexp.Regexp {
	return regexp.MustCompile(`metadata\s*(->>?|#>>?|@>|\?\||\?&|\?)`)
}

func clauseStart() *regexp.Regexp {
	return regexp.MustCompile(`\b(where|on|order\s+by|group\s+by|having)\b`)
}

func clauseEnd() *regexp.Regexp {
	return regexp.MustCompile(`\b(select|from|join|limit|returning|union|set|values|where|on|order\s+by|group\s+by|having)\b|;`)
}

func strings1(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) []string {
	t.Helper()

	rows, err := pool.Query(t.Context(), sql, args...)
	require.NoError(t, err)

	out, err := pgx.CollectRows(rows, pgx.RowTo[string])
	require.NoError(t, err)

	return out
}

func appTables(t *testing.T, env *testdb.Env) []string {
	t.Helper()

	return strings1(t, env.Owner, `select tablename from pg_tables where schemaname = 'app' order by 1`)
}

func userTables(t *testing.T, env *testdb.Env) []string {
	t.Helper()

	return lo.Without(appTables(t, env), globalTables()...)
}

func TestEveryAppTableHasRLS(t *testing.T) {
	env := testdb.New(t)

	rows := strings1(t, env.Owner, `
		select c.relname from pg_class c join pg_namespace n on n.oid = c.relnamespace
		where n.nspname = 'app' and c.relkind = 'r' and c.relname <> all($1)
		  and (not c.relrowsecurity or not exists (select 1 from pg_policy p where p.polrelid = c.oid))`, globalTables())

	assert.Empty(t, rows, "tables without RLS and a policy")
}

func TestAppRWCannotBypassRLS(t *testing.T) {
	env := testdb.New(t)

	var bypass, super bool
	require.NoError(t, env.Owner.QueryRow(t.Context(), `select rolbypassrls, rolsuper from pg_roles where rolname = 'app_rw'`).Scan(&bypass, &super))
	assert.False(t, bypass)
	assert.False(t, super)

	owned := strings1(t, env.Owner, `select tablename from pg_tables where schemaname = 'app' and tableowner = 'app_rw'`)
	assert.Empty(t, owned)
}

func TestCheckRoleRefusesRoleThatSkipsRLS(t *testing.T) {
	env := testdb.New(t)

	require.NoError(t, db.CheckRole(t.Context(), env.Pool))
	require.ErrorIs(t, db.CheckRole(t.Context(), env.Owner), db.ErrRoleSkipsRLS)
}

func TestEveryAppTableHasMetadata(t *testing.T) {
	env := testdb.New(t)

	for _, table := range lo.Without(appTables(t, env), "goose_db_version") {
		var typ, nullable, def string
		err := env.Owner.QueryRow(t.Context(), `
			select data_type, is_nullable, coalesce(column_default, '') from information_schema.columns
			where table_schema = 'app' and table_name = $1 and column_name = 'metadata'`, table).Scan(&typ, &nullable, &def)
		require.NoError(t, err, "app.%s has no metadata column", table)
		assert.Equal(t, "jsonb", typ, table)
		assert.Equal(t, "NO", nullable, table)
		assert.Equal(t, `'{}'::jsonb`, def, table)
	}
}

func TestSoftDeleteColumns(t *testing.T) {
	env := testdb.New(t)

	have := strings1(t, env.Owner, `
		select table_name from information_schema.columns
		where table_schema = 'app' and column_name = 'record_status' order by 1`)
	assert.Equal(t, softDeleteSet(), have)

	defaults := strings1(t, env.Owner, `
		select column_default from information_schema.columns
		where table_schema = 'app' and column_name = 'record_status'`)
	assert.Equal(t, lo.Times(len(softDeleteSet()), func(int) string { return activeText }), defaults)
}

func TestSecurityDefinerFunctionsLocked(t *testing.T) {
	env := testdb.New(t)

	locked := strings1(t, env.Owner, `
		select p.proname from pg_proc p join pg_namespace n on n.oid = p.pronamespace
		where n.nspname = 'app' and p.prosecdef
		  and (has_function_privilege('anon', p.oid, 'execute') or has_function_privilege('authenticated', p.oid, 'execute')
		       or not has_function_privilege('app_rw', p.oid, 'execute'))`)

	assert.Empty(t, locked)
}

func TestQueriesNoMetadataPredicates(t *testing.T) {
	_ = testdb.New(t)

	var sources []string

	for _, pattern := range []string{"../repository/postgres/*/queries.sql", "migrations/*.sql"} {
		files, err := filepath.Glob(pattern)
		require.NoError(t, err)

		sources = append(sources, files...)
	}

	for _, file := range sources {
		raw, err := os.ReadFile(file) //nolint:gosec // globbed migration and query files
		require.NoError(t, err)

		for _, hit := range metadataPredicates(string(raw)) {
			t.Errorf("%s: metadata key used in a predicate: %s", file, hit)
		}
	}
}

func TestQueriesFilterArchived(t *testing.T) {
	_ = testdb.New(t)

	files, err := filepath.Glob("../repository/postgres/*/queries.sql")
	require.NoError(t, err)

	reads := regexp.MustCompile(`(?i)\b(from|join)\s+app\.(` + strings.Join(softDeleteSet(), "|") + `)\b`)

	for _, file := range files {
		raw, err := os.ReadFile(file) //nolint:gosec // globbed migration and query files
		require.NoError(t, err)

		for _, query := range strings.Split(string(raw), "-- name:")[1:] {
			if reads.MatchString(query) && !strings.Contains(query, "record_status") && !strings.Contains(query, "-- reads-archived:") {
				t.Errorf("%s: query %q reads a soft-delete table without record_status", file, strings.Fields(query)[0])
			}
		}
	}
}

func metadataPredicates(sql string) []string {
	lowered := strings.ToLower(sql)

	var hits []string

	for _, start := range clauseStart().FindAllStringIndex(lowered, -1) {
		rest := lowered[start[1]:]

		end := len(rest)
		if loc := clauseEnd().FindStringIndex(rest); loc != nil {
			end = loc[0]
		}

		if metadataPred().MatchString(rest[:end]) {
			hits = append(hits, strings.TrimSpace(lowered[start[0]:start[1]+end]))
		}
	}

	return hits
}

type execer interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

type fixture func(ctx context.Context, q execer, user uuid.UUID) error

func insertItem(ctx context.Context, q execer, user uuid.UUID) (string, error) {
	id := types.GenerateUIDWithPrefix(types.PrefixItem)
	_, err := q.Exec(ctx, `insert into app.items (id, user_id, url, canonical_url, platform, source) values ($1, $2, 'https://x.test/a', $1, 'web', 'app')`, id, user)

	return id, err
}

func insertCollection(ctx context.Context, q execer, user uuid.UUID) (string, error) {
	id := types.GenerateUIDWithPrefix(types.PrefixFolder)
	_, err := q.Exec(ctx, `insert into app.collections (id, user_id, name) values ($1, $2, $1)`, id, user)

	return id, err
}

func exec(sql string, args func(user uuid.UUID) []any) fixture {
	return func(ctx context.Context, q execer, user uuid.UUID) error {
		_, err := q.Exec(ctx, sql, args(user)...)

		return err
	}
}

func fixtures() map[string]fixture {
	all := map[string]fixture{
		usersTable: exec(`insert into app.users (id, email) values ($1, 'x@x.test')`, func(u uuid.UUID) []any { return []any{u} }),
		"imports": exec(`insert into app.imports (id, user_id, platform, format, filename) values ($1, $2, 'web', 'x', 'x')`,
			func(u uuid.UUID) []any { return []any{types.GenerateUIDWithPrefix(types.PrefixImport), u} }),
		"usage":       exec(`insert into app.usage (user_id, month) values ($1, '2026-01-01')`, func(u uuid.UUID) []any { return []any{u} }),
		"usage_daily": exec(`insert into app.usage_daily (user_id, day) values ($1, '2026-01-01')`, func(u uuid.UUID) []any { return []any{u} }),
		"digest_events": exec(`insert into app.digest_events (id, user_id, item_ids) values ($1, $2, '{}')`,
			func(u uuid.UUID) []any { return []any{types.GenerateUIDWithPrefix(types.PrefixDigest), u} }),
		"devices": exec(`insert into app.devices (user_id, fcm_token) values ($1, $2)`,
			func(u uuid.UUID) []any { return []any{u, uuid.NewString()} }),
		"telegram_link_codes": exec(`insert into app.telegram_link_codes (code, user_id, expires_at) values ($1, $2, now())`,
			func(u uuid.UUID) []any { return []any{types.GenerateUIDWithPrefix("c"), u} }),
	}

	maps.Copy(all, itemFixtures())

	return all
}

func itemFixtures() map[string]fixture {
	return map[string]fixture{
		"items": func(ctx context.Context, q execer, user uuid.UUID) error {
			_, err := insertItem(ctx, q, user)

			return err
		},
		"collections": func(ctx context.Context, q execer, user uuid.UUID) error {
			_, err := insertCollection(ctx, q, user)

			return err
		},
		"item_embeddings": func(ctx context.Context, q execer, user uuid.UUID) error {
			item, err := insertItem(ctx, q, user)
			if err != nil {
				return err
			}

			_, err = q.Exec(ctx, `insert into app.item_embeddings (item_id, user_id, model, embedding) values ($1, $2, 'm', array_fill(0, array[1024])::extensions.vector)`, item, user)

			return err
		},
		"collection_items": func(ctx context.Context, q execer, user uuid.UUID) error {
			collection, err := insertCollection(ctx, q, user)
			if err != nil {
				return err
			}

			item, err := insertItem(ctx, q, user)
			if err != nil {
				return err
			}

			_, err = q.Exec(ctx, `insert into app.collection_items (collection_id, item_id, user_id) values ($1, $2, $3)`, collection, item, user)

			return err
		},
		"reminders": func(ctx context.Context, q execer, user uuid.UUID) error {
			item, err := insertItem(ctx, q, user)
			if err != nil {
				return err
			}

			_, err = q.Exec(ctx, `insert into app.reminders (id, user_id, item_id, due_at) values ($1, $2, $3, now())`, types.GenerateUIDWithPrefix(types.PrefixReminder), user, item)

			return err
		},
	}
}

func TestCrossUserRowsInvisible(t *testing.T) {
	env := testdb.New(t)
	a, b := env.NewUser(t), env.NewUser(t)
	byTable := fixtures()
	ctx := t.Context()

	for _, table := range userTables(t, env) {
		build, ok := byTable[table]
		require.True(t, ok, "add a fixture for %s", table)

		if table != usersTable {
			require.NoError(t, build(ctx, env.Owner, b.ID), table)
		}

		column := "user_id"
		if table == usersTable {
			column = "id"
		}

		err := db.WithUser(types.WithUserID(ctx, a.ID), env.Pool, func(tx pgx.Tx) error {
			var visible int
			require.NoError(t, tx.QueryRow(ctx, fmt.Sprintf(`select count(*) from app.%s where %s = $1`, table, column), b.ID).Scan(&visible))
			assert.Zero(t, visible, "%s: B's rows are visible to A", table)

			tag, err := tx.Exec(ctx, fmt.Sprintf(`update app.%s set metadata = metadata where %s = $1`, table, column), b.ID)
			require.NoError(t, err)
			assert.Zero(t, tag.RowsAffected(), "%s: A updated B's rows", table)

			tag, err = tx.Exec(ctx, fmt.Sprintf(`delete from app.%s where %s = $1`, table, column), b.ID)
			require.NoError(t, err)
			assert.Zero(t, tag.RowsAffected(), "%s: A deleted B's rows", table)

			return nil
		})
		require.NoError(t, err)

		err = db.WithUser(types.WithUserID(ctx, a.ID), env.Pool, func(tx pgx.Tx) error { return build(ctx, tx, b.ID) })
		require.Error(t, err, "%s: A inserted a row for B", table)
		assert.Contains(t, err.Error(), "row-level security", table)
	}
}

func TestCrossUserForeignKeysRefused(t *testing.T) {
	env := testdb.New(t)
	a, b := env.NewUser(t), env.NewUser(t)
	ctx := t.Context()

	itemOf := func(user uuid.UUID) string {
		id := types.GenerateUIDWithPrefix(types.PrefixItem)
		_, err := env.Owner.Exec(ctx, `insert into app.items (id, user_id, url, canonical_url, platform, source) values ($1, $2, 'https://x.test/a', $1, 'web', 'app')`, id, user)
		require.NoError(t, err)

		return id
	}
	collectionOf := func(user uuid.UUID) string {
		id := types.GenerateUIDWithPrefix(types.PrefixFolder)
		_, err := env.Owner.Exec(ctx, `insert into app.collections (id, user_id, name) values ($1, $2, $1)`, id, user)
		require.NoError(t, err)

		return id
	}

	itemA, itemB, collectionA, collectionB := itemOf(a.ID), itemOf(b.ID), collectionOf(a.ID), collectionOf(b.ID)

	attempts := map[string]struct {
		sql  string
		args []any
	}{
		"A's collection, B's item": {`insert into app.collection_items (collection_id, item_id, user_id) values ($1, $2, $3)`, []any{collectionA, itemB, a.ID}},
		"B's collection, A's item": {`insert into app.collection_items (collection_id, item_id, user_id) values ($1, $2, $3)`, []any{collectionB, itemA, a.ID}},
		"reminder on B's item":     {`insert into app.reminders (id, user_id, item_id, due_at) values ($1, $2, $3, now())`, []any{types.GenerateUIDWithPrefix(types.PrefixReminder), a.ID, itemB}},
		"embedding of B's item":    {`insert into app.item_embeddings (item_id, user_id, model, embedding) values ($1, $2, 'm', array_fill(0, array[1024])::extensions.vector)`, []any{itemB, a.ID}},
	}

	for name, attempt := range attempts {
		err := db.WithUser(types.WithUserID(ctx, a.ID), env.Pool, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, attempt.sql, attempt.args...)

			return err
		})

		var pgErr *pgconn.PgError

		require.ErrorAs(t, err, &pgErr, name)
		assert.Equal(t, "23503", pgErr.Code, name)
	}
}

func TestPublicViewColumns(t *testing.T) {
	env := testdb.New(t)
	a, b := env.NewUser(t), env.NewUser(t)
	ctx := t.Context()

	columns := strings1(t, env.Owner, `select column_name from information_schema.columns where table_schema = 'app' and table_name = 'public_collection_items' order by ordinal_position`)
	assert.Equal(t, publicViewCols(), columns)

	slugs := seedPublicView(t, env, a.ID, b.ID)

	count := func(slug string) (int, int) {
		var rows, withItem int
		require.NoError(t, env.Pool.QueryRow(ctx, `select count(*), count(title) + count(url) from app.public_collection_items where slug = $1`, slug).Scan(&rows, &withItem))

		return rows, withItem
	}

	rows, withItem := count(slugs["full"])
	assert.Equal(t, 1, rows)
	assert.Equal(t, 1, withItem)

	for _, empty := range []string{"empty", "archivedItem", "archivedLink"} {
		rows, withItem = count(slugs[empty])
		assert.Equal(t, 1, rows, empty)
		assert.Zero(t, withItem, empty)
	}

	rows, _ = count(slugs["archivedCollection"])
	assert.Zero(t, rows)

	var total int
	require.NoError(t, env.Pool.QueryRow(ctx, `select count(*) from app.public_collection_items where slug is null`).Scan(&total))
	assert.Zero(t, total)
}

func seedPublicView(t *testing.T, env *testdb.Env, a, b uuid.UUID) map[string]string {
	t.Helper()

	ctx := t.Context()
	exec := func(sql string, args ...any) {
		_, err := env.Owner.Exec(ctx, sql, args...)
		require.NoError(t, err)
	}
	collection := func(user uuid.UUID, slug *string, status string) string {
		id := types.GenerateUIDWithPrefix(types.PrefixFolder)
		exec(`insert into app.collections (id, user_id, name, public_slug, record_status) values ($1, $2, $1, $3, $4)`, id, user, slug, status)

		return id
	}
	item := func(user uuid.UUID, status string) string {
		id := types.GenerateUIDWithPrefix(types.PrefixItem)
		exec(`insert into app.items (id, user_id, url, canonical_url, platform, source, record_status) values ($1, $2, 'https://x.test/a', $1, 'web', 'app', $3)`, id, user, status)

		return id
	}
	link := func(c, i string, user uuid.UUID, status string) {
		exec(`insert into app.collection_items (collection_id, item_id, user_id, record_status) values ($1, $2, $3, $4)`, c, i, user, status)
	}

	slugs := map[string]string{"full": uuid.NewString(), "empty": uuid.NewString(), "archivedItem": uuid.NewString(), "archivedLink": uuid.NewString(), "archivedCollection": uuid.NewString()}

	full := collection(a, new(slugs["full"]), "active")
	link(full, item(a, "active"), a, "active")
	collection(a, new(slugs["empty"]), "active")
	archivedItem := collection(a, new(slugs["archivedItem"]), "active")
	link(archivedItem, item(a, "archived"), a, "active")
	archivedLink := collection(a, new(slugs["archivedLink"]), "active")
	link(archivedLink, item(a, "active"), a, "archived")
	archivedCollection := collection(a, new(slugs["archivedCollection"]), "archived")
	link(archivedCollection, item(a, "active"), a, "active")
	unpublished := collection(b, nil, "active")
	link(unpublished, item(b, "active"), b, "active")

	return slugs
}
