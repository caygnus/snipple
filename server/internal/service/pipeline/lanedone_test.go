package pipeline

import (
	"bytes"
	"encoding/json"
	"image"
	"image/jpeg"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"unicode"

	"github.com/danielgtaylor/huma/v2"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/fx"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"

	"github.com/omkar273/snipple/server/internal/analytics"
	"github.com/omkar273/snipple/server/internal/api/dto"
	"github.com/omkar273/snipple/server/internal/config"
	"github.com/omkar273/snipple/server/internal/domain/items"
	"github.com/omkar273/snipple/server/internal/domain/jobs"
	"github.com/omkar273/snipple/server/internal/domain/ports"
	"github.com/omkar273/snipple/server/internal/domain/ports/portstest"
	"github.com/omkar273/snipple/server/internal/repository"
	"github.com/omkar273/snipple/server/internal/service"
	aisvc "github.com/omkar273/snipple/server/internal/service/ai"
	itemsvc "github.com/omkar273/snipple/server/internal/service/items"
	"github.com/omkar273/snipple/server/internal/service/quota"
	"github.com/omkar273/snipple/server/internal/service/search"
	"github.com/omkar273/snipple/server/internal/testdb"
	"github.com/omkar273/snipple/server/internal/types"
	aigw "github.com/omkar273/snipple/server/pkg/ai"
	"github.com/omkar273/snipple/server/pkg/media"
	"github.com/omkar273/snipple/server/pkg/sources"
	"github.com/omkar273/snipple/server/pkg/sources/builtin"
)

const (
	reelURL      = "https://www.instagram.com/reel/C1abcDEF123/"
	topThree     = 3
	laneAudioSec = 10
)

const understandJSON = `{"title": "Poha recipe", "summary": "A quick poha breakfast recipe.", "summary_original": "झटपट पोहे की रेसिपी।", ` +
	`"key_points": ["rinse the flakes"], "tags": ["poha", "breakfast", "recipe"], "language": "hi", "content_type": "recipe", ` +
	`"ocr_text": "३ कप चावल", "structured": {"kind": "other", "recipe": {"ingredients": [], "steps": []}, "places": [], "products": [], "tools": []}, ` +
	`"folder": {"name": ""}}`

type lane struct {
	env         *testdb.Env
	user        testdb.User
	store       *media.Store
	searcher    ports.SearchService
	worker      *processWorker
	itemService itemsvc.ItemService
	logs        *observer.ObservedLogs
}

func newLane(t *testing.T, gatewayURL, gatewayKey string) *lane {
	t.Helper()

	t.Setenv("SNIPPLE_AI_GATEWAY_BASE_URL", gatewayURL)
	t.Setenv("SNIPPLE_AI_GATEWAY_API_KEY", gatewayKey)

	cfg, err := config.New()
	require.NoError(t, err)

	env := testdb.New(t)
	core, logs := observer.New(zapcore.InfoLevel)
	logger := zap.New(core)
	common := service.NewParams(cfg, logger, env.Pool, analytics.Nop())
	repos := repository.NewParams(env.Pool)
	rc, err := river.NewClient(riverpgxv5.New(env.Pool), &river.Config{Schema: "river"})
	require.NoError(t, err)

	q := quota.NewQuotaService(common, repository.NewQuotaRepository(repos), repository.NewItemRepository(repos), repository.NewJobQueue(repos, rc))

	var ai ports.AIService

	app := fx.New(
		fx.NopLogger, aigw.Module(),
		fx.Supply(cfg, env.Pool, logger, common),
		fx.Provide(aisvc.NewAIService, aisvc.GatewayConfig, func() repository.Params { return repos }, repository.NewSpendStore, func() ports.QuotaService { return q }),
		fx.Populate(&ai),
	)
	require.NoError(t, app.Err())

	reg := builtin.New(sources.Config{})
	store := media.New(t.TempDir())
	searcher := search.NewSearchService(common, repository.NewSearchRepository(repos), ai)
	itemService := itemsvc.NewItemService(
		common, repository.NewItemRepository(repos), repository.NewCollectionRepository(repos), repository.NewReminderRepository(repos),
		repository.NewJobQueue(repos, rc), reg, store, searcher,
	)
	user := env.NewUser(t)

	return &lane{
		env: env, user: user, store: store, searcher: searcher, logs: logs, itemService: itemService,
		worker: newProcessWorker(common, repository.NewPipelineRepository(repos), repository.NewItemRepository(repos), repository.NewCollectionRepository(repos), repository.NewJobQueue(repos, rc), ai, q, store, reg),
	}
}

func (l *lane) upload(t *testing.T, audio, frame []byte) string {
	t.Helper()

	part := func(body []byte) huma.FormFile {
		file := struct {
			*bytes.Reader
			io.Closer
		}{bytes.NewReader(body), io.NopCloser(nil)}

		return huma.FormFile{File: file, IsSet: true, Size: int64(len(body))}
	}

	form := &dto.UploadItemForm{Meta: `{"url": "` + reelURL + `"}`, Audio: part(audio), Frames: []huma.FormFile{part(frame)}}

	card, _, err := l.itemService.Upload(types.WithUserID(t.Context(), l.user.ID), form)
	require.NoError(t, err)

	return card.ID
}

func (l *lane) fetchJobs(t *testing.T, itemID string) int {
	t.Helper()

	var n int

	err := l.env.Owner.QueryRow(t.Context(),
		`select count(*) from river.river_job where kind = $1 and args @> jsonb_build_object('item_ids', jsonb_build_array($2::text), 'want', 'prepare')`,
		jobs.KindFetchItem, itemID).Scan(&n)
	require.NoError(t, err)

	return n
}

func (l *lane) playLane2(t *testing.T, itemID string) {
	t.Helper()

	src, err := l.store.Path("items/" + itemID + "/upload-audio")
	require.NoError(t, err)
	dst, err := l.store.Path("items/" + itemID + "/audio.m4a")
	require.NoError(t, err)

	raw, err := os.ReadFile(src) //nolint:gosec // a path from the test's own media store
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(dst, raw, 0o600)) //nolint:gosec // a path from the test's own media store

	_, err = l.env.Owner.Exec(t.Context(), `update app.items set audio_seconds = $2, status = 'queued' where id = $1`, itemID, laneAudioSec)
	require.NoError(t, err)
}

func (l *lane) process(t *testing.T, itemID string) {
	t.Helper()

	err := l.worker.Work(t.Context(), &river.Job[jobs.ProcessItem]{
		JobRow: &rivertype.JobRow{Attempt: 1, MaxAttempts: 6},
		Args:   jobs.ProcessItem{UserID: l.user.ID, ItemID: itemID, Depth: depthFull, Live: true},
	})
	require.NoError(t, err)
}

type processed struct{ Status, Language, Summary, SummaryOriginal, OCRText, Title string }

func (l *lane) row(t *testing.T, itemID string) processed {
	t.Helper()

	var p processed

	err := l.env.Owner.QueryRow(t.Context(),
		`select status, coalesce(language, ''), coalesce(summary, ''), coalesce(summary_original, ''), coalesce(ocr_text, ''), coalesce(title, '') from app.items where id = $1`,
		itemID).Scan(&p.Status, &p.Language, &p.Summary, &p.SummaryOriginal, &p.OCRText, &p.Title)
	require.NoError(t, err)

	return p
}

func (l *lane) assertMediaRemoved(t *testing.T, itemID string) {
	t.Helper()

	dir, err := l.store.Path("items/" + itemID)
	require.NoError(t, err)

	_, err = os.Stat(dir)
	assert.ErrorIs(t, err, os.ErrNotExist)
}

func (l *lane) find(t *testing.T, query, mode string, platforms ...string) []string {
	t.Helper()

	res, err := l.searcher.Search(types.WithUserID(t.Context(), l.user.ID), ports.SearchParams{Query: query, Mode: mode, Platforms: platforms})
	require.NoError(t, err)
	require.Equal(t, mode, res.ModeUsed)
	require.False(t, res.FellBackToKeyword, "the %s search fell back to keyword", mode)

	return lo.Map(res.Items, func(c items.Card, _ int) string { return c.ID })
}

func hasDevanagari(s string) bool {
	return lo.ContainsBy([]rune(s), func(r rune) bool { return unicode.Is(unicode.Devanagari, r) })
}

func syntheticAudio() []byte {
	return append([]byte("\x00\x00\x00\x18ftypmp42\x00\x00\x00\x00mp42isom"), make([]byte, 1000)...)
}

func syntheticFrame(t *testing.T) []byte {
	t.Helper()

	var buf bytes.Buffer
	require.NoError(t, jpeg.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 1, 1)), nil))

	return buf.Bytes()
}

type gateway struct{ understandCalls, transcribeCalls, embedCalls int }

func newGateway(t *testing.T) (*httptest.Server, *gateway) {
	t.Helper()

	g := &gateway{}
	embedder := &portstest.FakeAI{}
	mux := http.NewServeMux()

	mux.HandleFunc("POST /v4/ai/transcription-model", func(w http.ResponseWriter, _ *http.Request) {
		g.transcribeCalls++

		reply(t, w, map[string]json.RawMessage{
			"text": quote(t, "आज हम पोहे बनाएंगे"), "language": quote(t, "hi"), "durationInSeconds": json.RawMessage("10"),
		})
	})

	mux.HandleFunc("POST /v1/messages", func(w http.ResponseWriter, _ *http.Request) {
		g.understandCalls++

		reply(t, w, map[string]json.RawMessage{
			"id": quote(t, "msg_1"), "type": quote(t, "message"), "role": quote(t, "assistant"), "model": quote(t, "claude-haiku-5-5"),
			"content":     json.RawMessage(`[{"type": "text", "text": ` + string(quote(t, understandJSON)) + `}]`),
			"stop_reason": quote(t, "end_turn"),
			"usage":       json.RawMessage(`{"input_tokens": 1000, "output_tokens": 200}`),
		})
	})

	mux.HandleFunc("POST /v1/embeddings", func(w http.ResponseWriter, r *http.Request) {
		g.embedCalls++

		var in struct {
			Input []string `json:"input"`
		}

		err := json.NewDecoder(r.Body).Decode(&in)
		if !assert.NoError(t, err) {
			http.Error(w, err.Error(), http.StatusBadRequest)

			return
		}

		vecs, err := embedder.Embed(r.Context(), in.Input, ports.EmbedKind(""))
		if !assert.NoError(t, err) {
			http.Error(w, err.Error(), http.StatusInternalServerError)

			return
		}

		data := lo.Map(vecs, func(v []float32, _ int) map[string]json.RawMessage { //nolint:forbidigo // embedding vectors are floats
			raw, err := json.Marshal(v)
			require.NoError(t, err)

			return map[string]json.RawMessage{"embedding": raw}
		})

		reply(t, w, map[string]json.RawMessage{"data": marshal(t, data), "usage": json.RawMessage(`{"total_tokens": 10}`)})
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	return srv, g
}

func quote(t *testing.T, s string) json.RawMessage {
	t.Helper()

	return marshal(t, s)
}

func marshal[T any](t *testing.T, v T) json.RawMessage {
	t.Helper()

	raw, err := json.Marshal(v)
	require.NoError(t, err)

	return raw
}

func reply(t *testing.T, w http.ResponseWriter, body map[string]json.RawMessage) {
	t.Helper()

	w.Header().Set("Content-Type", "application/json")
	require.NoError(t, json.NewEncoder(w).Encode(body))
}

func TestLaneDoneReelToSearch(t *testing.T) {
	srv, gw := newGateway(t)
	l := newLane(t, srv.URL, "test-key")

	itemID := l.upload(t, syntheticAudio(), syntheticFrame(t))
	require.Equal(t, 1, l.fetchJobs(t, itemID), "an upload with audio must queue fetch_item with want=prepare")

	l.playLane2(t, itemID)
	l.process(t, itemID)

	got := l.row(t, itemID)
	assert.Equal(t, "ready", got.Status)
	assert.Equal(t, "hi", got.Language)
	assert.True(t, hasDevanagari(got.SummaryOriginal), "summary_original %q has no Devanagari", got.SummaryOriginal)
	assert.Equal(t, "३ कप चावल", got.OCRText)
	l.assertMediaRemoved(t, itemID)
	assert.Equal(t, 1, gw.transcribeCalls)
	assert.Equal(t, 1, gw.understandCalls)

	for _, mode := range []string{"keyword", "embedding", "hybrid"} {
		assert.Contains(t, lo.Slice(l.find(t, "poha", mode), 0, topThree), itemID, mode)
		assert.Contains(t, l.find(t, "poha", mode, "instagram"), itemID, mode+" with platform=instagram")
		assert.Empty(t, l.find(t, "poha", mode, "youtube"), mode+" with platform=youtube")
	}
}
