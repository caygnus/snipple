package public_test

import (
	"crypto/rand"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/repository"
	"github.com/omkar273/snipple/server/internal/service/public"
	"github.com/omkar273/snipple/server/internal/testdb"
)

type page struct {
	status int
	header http.Header
	body   string
}

func newSlug() string { return strings.ToLower(rand.Text()) }

func fetch(t *testing.T, env *testdb.Env, slug string) page {
	t.Helper()

	mux := http.NewServeMux()
	mux.Handle("GET /c/{slug}", public.NewHandler(repository.NewPublicRepository(repository.NewParams(env.Pool)), zap.NewNop()))

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, srv.URL+"/c/"+slug, http.NoBody)
	require.NoError(t, err)

	resp, err := srv.Client().Do(req)
	require.NoError(t, err)

	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	return page{status: resp.StatusCode, header: resp.Header, body: string(body)}
}

func TestPublicPageShowsOnlyTitleSummaryNoteAndLink(t *testing.T) {
	env := testdb.New(t)
	owner := env.NewUser(t).ID
	slug := newSlug()

	item := env.NewItem(t, owner, testdb.Item{
		Title: "Garlic noodles", Summary: "A quick noodle recipe", Note: "make this on Friday", URL: "https://example.test/post/1",
		Caption: "CAPTION-FROM-A-STRANGER",
	})
	_, err := env.Owner.Exec(t.Context(), `
		update app.items set transcript = 'TRANSCRIPT-FROM-A-STRANGER', ocr_text = 'OCR-FROM-A-STRANGER', page_text = 'PAGETEXT-FROM-A-STRANGER',
			thumbnail_url = 'https://cdn.example.test/THUMB.jpg', author_name = 'AUTHOR-NAME', author_handle = 'AUTHOR-HANDLE' where id = $1`, item)
	require.NoError(t, err)

	env.Link(t, owner, env.NewCollection(t, owner, testdb.Collection{Name: "Dinner ideas", Slug: slug}), item, false)

	got := fetch(t, env, slug)

	assert.Equal(t, http.StatusOK, got.status)

	for _, shown := range []string{"Dinner ideas", "Garlic noodles", "A quick noodle recipe", "make this on Friday", `href="https://example.test/post/1"`} {
		assert.Contains(t, got.body, shown)
	}

	for _, hidden := range []string{
		"CAPTION-FROM-A-STRANGER", "TRANSCRIPT-FROM-A-STRANGER", "OCR-FROM-A-STRANGER", "PAGETEXT-FROM-A-STRANGER", "THUMB.jpg", "AUTHOR-NAME", "AUTHOR-HANDLE", "<img",
	} {
		assert.NotContains(t, got.body, hidden)
	}
}

func TestPublicPageEscapesOwnerText(t *testing.T) {
	env := testdb.New(t)
	owner := env.NewUser(t).ID
	slug := newSlug()

	item := env.NewItem(t, owner, testdb.Item{Title: "<script>alert(1)</script>", Note: `"><img src=x onerror=alert(2)>`})
	env.Link(t, owner, env.NewCollection(t, owner, testdb.Collection{Name: "<b>folder</b>", Slug: slug}), item, false)

	got := fetch(t, env, slug)

	assert.Equal(t, http.StatusOK, got.status)
	assert.NotContains(t, got.body, "<script>alert(1)")
	assert.NotContains(t, got.body, "<img")
	assert.NotContains(t, got.body, "<b>folder</b>")
	assert.Contains(t, got.header.Get("Content-Security-Policy"), "default-src 'none'")
	assert.Equal(t, "no-referrer", got.header.Get("Referrer-Policy"))
}

func TestPublicPageArchivedAndUnpublishedAreHidden(t *testing.T) {
	env := testdb.New(t)
	owner := env.NewUser(t).ID

	liveSlug, goneSlug, unpublished := newSlug(), newSlug(), env.NewCollection(t, owner, testdb.Collection{Name: "private"})

	live := env.NewItem(t, owner, testdb.Item{Title: "kept-title"})
	archivedItem := env.NewItem(t, owner, testdb.Item{Title: "archived-item-title", Archived: true})
	unlinked := env.NewItem(t, owner, testdb.Item{Title: "unlinked-title"})
	inGone := env.NewItem(t, owner, testdb.Item{Title: "in-archived-folder"})

	folder := env.NewCollection(t, owner, testdb.Collection{Name: "live", Slug: liveSlug})
	env.Link(t, owner, folder, live, false)
	env.Link(t, owner, folder, archivedItem, false)
	env.Link(t, owner, folder, unlinked, true)
	env.Link(t, owner, env.NewCollection(t, owner, testdb.Collection{Name: "gone", Slug: goneSlug, Archived: true}), inGone, false)
	env.Link(t, owner, unpublished, live, false)

	got := fetch(t, env, liveSlug)

	assert.Equal(t, http.StatusOK, got.status)
	assert.Contains(t, got.body, "kept-title")
	assert.NotContains(t, got.body, "archived-item-title")
	assert.NotContains(t, got.body, "unlinked-title")

	for name, slug := range map[string]string{"archived folder": goneSlug, "unknown slug": newSlug(), "malformed slug": "NOT-A-SLUG"} {
		missing := fetch(t, env, slug)

		assert.Equal(t, http.StatusNotFound, missing.status, name)
		assert.NotContains(t, missing.body, "in-archived-folder", name)
		assert.Equal(t, "no-store", missing.header.Get("Cache-Control"), name)
	}
}
