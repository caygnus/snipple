// Package testdb gives tests a real local Supabase: an app_rw pool, an owner pool for
// fixtures and real auth users. It never migrates; run bun run db:reset first.
package testdb

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/caygnus/snipple/server/internal/db"
)

// AppRWURL is the local app_rw login that A-04's migrate:local sets up.
const AppRWURL = "postgresql://app_rw:app_rw_local@127.0.0.1:54322/postgres" //nolint:gosec // the fixed local password

// Env is one test's database and Supabase handles.
type Env struct {
	Pool        *pgxpool.Pool // app_rw
	Owner       *pgxpool.Pool // fixtures only
	SupabaseURL string
	AnonKey     string
	ServiceKey  string
}

// User is a real Supabase auth user with an app.users row.
type User struct {
	ID          uuid.UUID
	Email       string
	AccessToken string
}

type status struct {
	dbURL, apiURL, anonKey, serviceKey string
	err                                error
}

var (
	statusOnce sync.Once //nolint:gochecknoglobals // supabase status runs once per test binary
	cached     status    //nolint:gochecknoglobals // the cached answer
)

func readStatus() status {
	statusOnce.Do(func() {
		out, err := exec.Command("bunx", "supabase@3.6.0", "status", "-o", "env").Output() //nolint:noctx // a one-off CLI call
		if err != nil {
			cached.err = err

			return
		}

		env := map[string]string{}

		for line := range strings.SplitSeq(string(out), "\n") {
			if k, v, ok := strings.Cut(line, "="); ok {
				env[k] = strings.Trim(v, `"`)
			}
		}

		cached = status{
			dbURL: env["DB_URL"], apiURL: env["API_URL"],
			anonKey:    first(env["ANON_KEY"], env["PUBLISHABLE_KEY"]),
			serviceKey: first(env["SERVICE_ROLE_KEY"], env["SECRET_KEY"]),
		}
	})

	return cached
}

func first(a, b string) string {
	if a != "" {
		return a
	}

	return b
}

// New connects to the local stack, skipping the test when it is down (failing under CI).
func New(t *testing.T) *Env {
	t.Helper()

	st := readStatus()
	if st.err != nil || st.dbURL == "" {
		unavailable(t, fmt.Sprintf("local Supabase is not running: run supabase start (%v)", st.err))
	}

	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()

	owner, err := db.Open(ctx, st.dbURL)
	if err != nil {
		unavailable(t, "local Supabase is not running: run supabase start")
	}

	t.Cleanup(owner.Close)

	var table *string
	if err := owner.QueryRow(ctx, "select to_regclass('app.users')::text").Scan(&table); err != nil || table == nil {
		t.Fatal("schema not migrated: run bun run db:reset")
	}

	pool, err := db.Open(ctx, AppRWURL)
	if err != nil {
		t.Fatalf("open app_rw pool: %v", err)
	}

	t.Cleanup(pool.Close)

	return &Env{Pool: pool, Owner: owner, SupabaseURL: st.apiURL, AnonKey: st.anonKey, ServiceKey: st.serviceKey}
}

func unavailable(t *testing.T, msg string) {
	t.Helper()

	if os.Getenv("CI") == "true" {
		t.Fatal(msg)
	}

	t.Skip(msg)
}

// NewUser creates an auth user through the admin API, signs it in and inserts its app.users row.
func (e *Env) NewUser(t *testing.T) User {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()

	email := fmt.Sprintf("test-%s@example.test", uuid.NewString()) //nolint:forbidigo // a throwaway email, not an entity id
	password := uuid.NewString()                                   //nolint:forbidigo // a throwaway password

	created := post[createUser, userID](ctx, t, e, "/auth/v1/admin/users", e.ServiceKey, createUser{Email: email, Password: password, EmailConfirm: true})
	session := post[signIn, tokens](ctx, t, e, "/auth/v1/token?grant_type=password", e.AnonKey, signIn{Email: email, Password: password})

	err := db.WithUser(ctx, e.Pool, created.ID, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, "insert into app.users (id, email) values ($1, $2)", created.ID, email)

		return err
	})
	if err != nil {
		t.Fatalf("insert app.users: %v", err)
	}

	return User{ID: created.ID, Email: email, AccessToken: session.AccessToken}
}

func post[B, R any](ctx context.Context, t *testing.T, e *Env, path, key string, body B) R { //nolint:ireturn // a generic result, not an interface
	t.Helper()

	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal %s: %v", path, err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, e.SupabaseURL+path, bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("build %s: %v", path, err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Apikey", key)
	req.Header.Set("Authorization", "Bearer "+key)

	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		t.Fatalf("post %s: %v", path, err)
	}

	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode >= http.StatusMultipleChoices {
		t.Fatalf("post %s: status %d", path, resp.StatusCode)
	}

	var out R
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode %s: %v", path, err)
	}

	return out
}

type (
	createUser struct {
		Email        string `json:"email"`
		Password     string `json:"password"`
		EmailConfirm bool   `json:"email_confirm"`
	}
	signIn struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	userID struct {
		ID uuid.UUID `json:"id"`
	}
	tokens struct {
		AccessToken string `json:"access_token"`
	}
)
