package db_test

import (
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/omkar273/snipple/server/internal/testdb"
)

type anonResponse struct {
	status int
	body   string
}

func anonRequest(t *testing.T, method, url, key, profile string) anonResponse {
	t.Helper()

	req, err := http.NewRequestWithContext(t.Context(), method, url, strings.NewReader("{}")) //nolint:gosec // G704: url is the local Supabase endpoint from the test env
	require.NoError(t, err)

	req.Header.Set("Apikey", key)
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")

	if profile != "" {
		req.Header.Set("Accept-Profile", profile)
		req.Header.Set("Content-Profile", profile)
	}

	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req) //nolint:gosec // G704: request targets the local Supabase endpoint
	require.NoError(t, err)

	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	return anonResponse{status: resp.StatusCode, body: string(body)}
}

func TestAnonKeySeesNothing(t *testing.T) {
	env := testdb.New(t)

	base, key := env.SupabaseURL, env.AnonKey
	if url := os.Getenv("SUPABASE_URL"); url != "" {
		base, key = url, os.Getenv("SUPABASE_ANON_KEY")
	}

	status := anonRequest(t, http.MethodGet, base+"/rest/v1/items", key, "app").status
	assert.Equal(t, http.StatusNotAcceptable, status)

	root := anonRequest(t, http.MethodGet, base+"/rest/v1/", key, "").body

	functions := strings1(t, env.Owner, `select p.proname from pg_proc p join pg_namespace n on n.oid = p.pronamespace where n.nspname = 'app' and p.prokind = 'f'`)

	for _, table := range appTables(t, env) {
		for _, method := range []string{http.MethodGet, http.MethodPost} {
			status = anonRequest(t, method, base+"/rest/v1/"+table, key, "").status
			assert.Equal(t, http.StatusNotFound, status, "%s /rest/v1/%s", method, table)
		}

		assert.NotContains(t, root, "/"+table+`"`, table)
	}

	for _, fn := range functions {
		status = anonRequest(t, http.MethodPost, base+"/rest/v1/rpc/"+fn, key, "").status
		assert.Equal(t, http.StatusNotFound, status, "rpc/%s", fn)
	}
}
