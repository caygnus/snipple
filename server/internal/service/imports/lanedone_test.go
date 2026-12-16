package imports

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/analytics"
	"github.com/omkar273/snipple/server/internal/api/dto"
	"github.com/omkar273/snipple/server/internal/config"
	"github.com/omkar273/snipple/server/internal/db"
	domain "github.com/omkar273/snipple/server/internal/domain/imports"
	"github.com/omkar273/snipple/server/internal/domain/jobs"
	"github.com/omkar273/snipple/server/internal/repository"
	"github.com/omkar273/snipple/server/internal/rest/middleware"
	"github.com/omkar273/snipple/server/internal/service"
	"github.com/omkar273/snipple/server/internal/service/fetcher"
	"github.com/omkar273/snipple/server/internal/testdb"
	"github.com/omkar273/snipple/server/internal/types"
	"github.com/omkar273/snipple/server/pkg/fetch"
	"github.com/omkar273/snipple/server/pkg/media"
	"github.com/omkar273/snipple/server/pkg/sources"
	"github.com/omkar273/snipple/server/pkg/sources/builtin"
	"github.com/omkar273/snipple/server/pkg/sources/tiktok"
)

const (
	laneInstagram  = "instagram"
	laneTikTok     = "tiktok"
	laneRunLimit   = 60 * time.Second
	lanePoll       = 200 * time.Millisecond
	laneLiveAt     = 50
	laneCaptioned  = 150
	laneBlocked    = 5
	laneGone       = 5
	laneBare       = 150
	laneTikTokSize = 20
	laneMaker      = "maker"
)

type exportLabel struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

type exportPost struct {
	Timestamp int64         `json:"timestamp"`
	Labels    []exportLabel `json:"label_values"`
}

type tiktokVideo struct {
	Date string `json:"date"`
	Link string `json:"link"`
}

type tiktokFavorites struct {
	List []tiktokVideo `json:"FavoriteVideoList"`
}

type tiktokActivity struct {
	Favorites tiktokFavorites `json:"Favorite Videos"`
}

type tiktokExport struct {
	Activity tiktokActivity `json:"Your Activity"`
}

type ytEntry struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Uploader    string `json:"uploader"`
	Channel     string `json:"channel"`
}

type oembedReply struct {
	Title        string `json:"title"`
	AuthorName   string `json:"author_name"`
	AuthorURL    string `json:"author_url"`
	ThumbnailURL string `json:"thumbnail_url"`
}

type eventProps struct {
	Platform string `json:"platform"`
	Count    int    `json:"count"`
	Failed   int    `json:"failed"`
}

type sentEvent struct {
	Event      string     `json:"event"`
	DistinctID string     `json:"distinct_id"`
	Properties eventProps `json:"properties"`
}

func zipOf(t *testing.T, name string, body []byte) []byte {
	t.Helper()

	var buf bytes.Buffer

	w := zip.NewWriter(&buf)

	f, err := w.Create(name)
	require.NoError(t, err)

	_, err = f.Write(body)
	require.NoError(t, err)
	require.NoError(t, w.Close())

	return buf.Bytes()
}

func instagramPost(code, caption string, ts int64) exportPost {
	labels := []exportLabel{{Label: "URL", Value: "https://www.instagram.com/p/" + code + "/"}}
	if caption != "" {
		labels = append(labels, exportLabel{Label: "Caption", Value: caption})
	}

	return exportPost{Timestamp: ts, Labels: labels}
}

func instagramExport(t *testing.T) []byte {
	t.Helper()

	bare := lo.Times(laneBlocked, func(i int) string { return fmt.Sprintf("BLOCK%02d", i+1) })
	bare = append(bare, lo.Times(laneGone, func(i int) string { return fmt.Sprintf("GONE%02d", i+1) })...)
	bare = append(bare, lo.Times(laneBare-laneBlocked-laneGone, func(i int) string { return fmt.Sprintf("PLAIN%03d", i+1) })...)

	posts := lo.Map(bare, func(code string, i int) exportPost { return instagramPost(code, "", int64(1_800_000_000-2*i)) })
	posts = append(posts, lo.Times(laneCaptioned, func(i int) exportPost {
		return instagramPost(fmt.Sprintf("CAPT%03d", i+1), fmt.Sprintf("saved recipe %03d #food", i+1), int64(1_800_000_000-2*i-1))
	})...)

	raw, err := json.Marshal(posts)
	require.NoError(t, err)
	require.Len(t, posts, laneCaptioned+laneBare)

	return zipOf(t, "your_instagram_activity/saved/saved_posts.json", raw)
}

func tiktokExportZip(t *testing.T) []byte {
	t.Helper()

	list := lo.Times(laneTikTokSize, func(i int) tiktokVideo {
		return tiktokVideo{Date: "2024-01-02 03:04:05", Link: fmt.Sprintf("https://www.tiktok.com/@"+laneMaker+"/video/70000000000000%05d", i+1)}
	})

	raw, err := json.Marshal(tiktokExport{Activity: tiktokActivity{Favorites: tiktokFavorites{List: list}}})
	require.NoError(t, err)

	return zipOf(t, "user_data_tiktok.json", raw)
}

func writeJSON[T any](w http.ResponseWriter, v T) {
	raw, err := json.Marshal(v)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)

		return
	}

	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(raw)
}

func fakeFetcher(t *testing.T) *httptest.Server {
	t.Helper()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req fetch.FetchRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)

			return
		}

		var resp fetch.FetchResponse

		switch {
		case strings.Contains(req.URL, "/BLOCK0"):
			resp = fetch.FetchResponse{Blocked: true, BlockReason: fetch.BlockPlatform}
		case strings.Contains(req.URL, "/GONE0"):
			resp = fetch.FetchResponse{Error: fetch.ErrGone}
		default:
			code := lo.LastOrEmpty(strings.Split(strings.Trim(req.URL, "/"), "/"))

			entry, err := json.Marshal(ytEntry{ID: code, Title: "reel " + code, Description: "found it #saved", Uploader: laneMaker, Channel: laneMaker})
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)

				return
			}

			resp = fetch.FetchResponse{Entries: []json.RawMessage{entry}}
		}

		writeJSON(w, resp)
	}))
	t.Cleanup(srv.Close)

	return srv
}

func fakeOEmbed(t *testing.T) *httptest.Server {
	t.Helper()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, oembedReply{
			Title: "a clip #saved", AuthorName: laneMaker, AuthorURL: "https://www.tiktok.com/@" + laneMaker, ThumbnailURL: "https://example.test/t.jpg",
		})
	}))
	t.Cleanup(srv.Close)

	return srv
}

type fakePostHog struct {
	*httptest.Server

	mu     sync.Mutex
	events []sentEvent
}

func newFakePostHog(t *testing.T) *fakePostHog {
	t.Helper()

	f := &fakePostHog{}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Batch []sentEvent `json:"batch"`
		}

		_ = json.NewDecoder(r.Body).Decode(&body)

		f.mu.Lock()
		f.events = append(f.events, body.Batch...)
		f.mu.Unlock()

		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(f.Close)

	return f
}

func (f *fakePostHog) named(event string) []sentEvent {
	f.mu.Lock()
	defer f.mu.Unlock()

	return lo.Filter(f.events, func(e sentEvent, _ int) bool { return e.Event == event })
}

type recordedProcess struct {
	river.WorkerDefaults[jobs.ProcessItem]

	pool *pgxpool.Pool

	mu    sync.Mutex
	order []string
}

func (w *recordedProcess) Work(ctx context.Context, job *river.Job[jobs.ProcessItem]) error {
	err := db.WithTx(types.WithUserID(ctx, job.Args.UserID), w.pool, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, "update app.items set processed_at = now(), status = case when status = 'blocked' then status else 'ready' end where id = $1", job.Args.ItemID)

		return err
	})
	if err != nil {
		return err
	}

	w.mu.Lock()
	w.order = append(w.order, job.Args.ItemID)
	w.mu.Unlock()

	return nil
}

func (w *recordedProcess) processed() []string {
	w.mu.Lock()
	defer w.mu.Unlock()

	return lo.Uniq(w.order)
}

func importsAPI(t *testing.T, s ImportService, userID uuid.UUID) humatest.TestAPI { //nolint:ireturn // humatest returns its interface
	t.Helper()

	middleware.UseErrorShape(analytics.Nop(), zap.NewNop())

	_, a := humatest.New(t)

	huma.Register(a, huma.Operation{Method: http.MethodPost, Path: "/v1/imports", DefaultStatus: http.StatusAccepted, MaxBodyBytes: 100 << 20},
		func(ctx context.Context, in *dto.CreateImportInput) (*dto.CreateImportOutput, error) {
			form := in.RawBody.Data()

			defer form.File.Close() //nolint:errcheck // a close failure on a read-only upload part changes nothing

			im, err := s.Create(types.WithUserID(ctx, userID), form)
			if err != nil {
				return nil, err
			}

			return &dto.CreateImportOutput{Body: laneImport(*im)}, nil
		})
	huma.Register(a, huma.Operation{Method: http.MethodGet, Path: "/v1/imports/{id}"},
		func(ctx context.Context, in *dto.GetImportInput) (*dto.GetImportOutput, error) {
			im, err := s.Get(types.WithUserID(ctx, userID), string(in.ID))
			if err != nil {
				return nil, err
			}

			return &dto.GetImportOutput{Body: laneImport(*im)}, nil
		})

	return a
}

func upload(t *testing.T, ta humatest.TestAPI, platform, filename string, data []byte) dto.Import {
	t.Helper()

	var body bytes.Buffer

	mw := multipart.NewWriter(&body)

	part, err := mw.CreateFormFile("file", filename)
	require.NoError(t, err)

	_, err = part.Write(data)
	require.NoError(t, err)
	require.NoError(t, mw.WriteField("platform", platform))
	require.NoError(t, mw.Close())

	resp := ta.Post("/v1/imports", "Content-Type: "+mw.FormDataContentType(), &body)
	require.Equal(t, http.StatusAccepted, resp.Code, resp.Body.String())

	var im dto.Import
	require.NoError(t, json.Unmarshal(resp.Body.Bytes(), &im))

	return im
}

func current(t *testing.T, ta humatest.TestAPI, id dto.ImportID) dto.Import {
	t.Helper()

	resp := ta.Get("/v1/imports/" + string(id))
	require.Equal(t, http.StatusOK, resp.Code, resp.Body.String())

	var im dto.Import
	require.NoError(t, json.Unmarshal(resp.Body.Bytes(), &im))

	return im
}

type itemRow struct {
	ID       string
	UserID   uuid.UUID
	URL      string
	Status   string
	Error    string
	Attempts int
}

func itemsOf(ctx context.Context, t *testing.T, owner *pgxpool.Pool, userIDs ...uuid.UUID) []itemRow {
	t.Helper()

	rows, err := owner.Query(ctx, "select id, user_id, canonical_url, status, coalesce(error, ''), fetch_attempts::int from app.items where user_id = any($1)", userIDs)
	require.NoError(t, err)

	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (itemRow, error) {
		var r itemRow

		err := row.Scan(&r.ID, &r.UserID, &r.URL, &r.Status, &r.Error, &r.Attempts)

		return r, err
	})
	require.NoError(t, err)

	return out
}

type laneStack struct {
	rc      *river.Client[pgx.Tx]
	svc     ImportService
	an      *analytics.Client
	ph      *fakePostHog
	process *recordedProcess
	unpause func(ctx context.Context)
}

func startRiver(t *testing.T, pool *pgxpool.Pool, workers *river.Workers) *river.Client[pgx.Tx] {
	t.Helper()

	rc, err := river.NewClient(riverpgxv5.New(pool), &river.Config{
		Schema: "river",
		Queues: map[string]river.QueueConfig{
			jobs.QueueFetch:    {MaxWorkers: 4},
			jobs.QueueBulk:     {MaxWorkers: 3},
			jobs.QueuePeriodic: {MaxWorkers: 2},
			jobs.QueueLive:     {MaxWorkers: 8},
		},
		Workers:           workers,
		FetchPollInterval: 100 * time.Millisecond,
		PeriodicJobs: []*river.PeriodicJob{river.NewPeriodicJob(
			river.PeriodicInterval(time.Second),
			func() (river.JobArgs, *river.InsertOpts) { return jobs.ImportTick{}, nil },
			&river.PeriodicJobOpts{RunOnStart: true},
		)},
	})
	require.NoError(t, err)
	require.NoError(t, rc.Start(t.Context()))

	t.Cleanup(func() {
		stopCtx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), 20*time.Second)
		defer cancel()

		_ = rc.Stop(stopCtx)
	})

	return rc
}

func startLane(t *testing.T, env *testdb.Env, userIDs []uuid.UUID) *laneStack {
	t.Helper()

	users := lo.Map(userIDs, func(id uuid.UUID, _ int) string { return id.String() })
	pacingKeys := []string{laneInstagram, laneInstagram + metaSuffix, laneTikTok, laneTikTok + metaSuffix}

	unpause := func(ctx context.Context) {
		_, err := env.Owner.Exec(ctx, "update app.fetch_pacing set paused_until = '-infinity', next_allowed_at = '-infinity' where platform = any($1)", pacingKeys)
		require.NoError(t, err)

		_, err = env.Owner.Exec(ctx, "update river.river_job set state = 'available', scheduled_at = now() where state = 'scheduled' and kind = $1 and args->>'user_id' = any($2)", jobs.KindFetchItem, users)
		require.NoError(t, err)
	}

	t.Cleanup(func() { unpause(context.WithoutCancel(t.Context())) })

	ph := newFakePostHog(t)
	cfg := &config.Configuration{}
	cfg.PostHog.Enabled = true
	cfg.PostHog.Key, cfg.PostHog.Host, cfg.PostHog.Environment = "phc_test", ph.URL, "test"

	logger := zap.NewNop()
	an := analytics.New(cfg, func(context.Context) (bool, error) { return false, nil }, logger)

	t.Cleanup(tiktok.SetOEmbed(fakeOEmbed(t).URL, 0))

	reg := builtin.New(sources.Config{})
	store := media.New(t.TempDir())

	common := service.NewParams(cfg, logger, env.Pool, an)
	repos := repository.NewParams(env.Pool)
	repo, folders := repository.NewImportRepository(repos), repository.NewCollectionRepository(repos)

	inserter, err := river.NewClient(riverpgxv5.New(env.Pool), &river.Config{Schema: "river"})
	require.NoError(t, err)

	queue := repository.NewJobQueue(repos, inserter)

	fetchWorker := fetcher.NewFetchWorker(common, repository.NewFetchRepository(repos), repository.NewItemRepository(repos), queue, fetch.NewClient(fetch.Config{ServiceURL: fakeFetcher(t).URL}), store, reg, &http.Client{Timeout: 10 * time.Second})
	fetchWorker.GapFor = func(string) fetch.Gap { return fetch.Gap{Max: time.Nanosecond} }

	process := &recordedProcess{pool: env.Pool}

	workers := river.NewWorkers()
	Register(common, repo, folders, queue, reg, store)(workers)
	fetcher.RegisterFetch(fetchWorker)(workers)
	river.AddWorker(workers, process)

	rc := startRiver(t, env.Pool, workers)

	return &laneStack{rc: rc, svc: NewImportService(common, repo, folders, queue, reg, store), an: an, ph: ph, process: process, unpause: unpause}
}

type laneRun struct {
	a, b   dto.Import
	liveID string
}

func (l *laneStack) saveLive(ctx context.Context, t *testing.T, env *testdb.Env) string {
	userID := types.UserID(ctx)

	t.Helper()

	id := types.GenerateUIDWithPrefix(types.PrefixItem)

	_, err := env.Owner.Exec(ctx,
		"insert into app.items (id, user_id, url, canonical_url, platform, source) values ($1, $2, 'https://www.instagram.com/reel/LIVE0001/', 'https://instagram.com/p/LIVE0001', 'instagram', 'app')",
		id, userID)
	require.NoError(t, err)

	_, err = l.rc.Insert(ctx, jobs.FetchItem{UserID: userID, ItemIDs: []string{id}, Want: string(fetch.WantMedia), Live: true}, nil)
	require.NoError(t, err)

	return id
}

func (l *laneStack) await(ctx context.Context, t *testing.T, env *testdb.Env, userA uuid.UUID, apiA, apiB humatest.TestAPI, idA, idB dto.ImportID) laneRun {
	t.Helper()

	var (
		run      laneRun
		previous = map[dto.ImportID]int{}
	)

	for deadline := time.Now().Add(laneRunLimit); time.Now().Before(deadline); time.Sleep(lanePoll) {
		l.unpause(ctx)

		run.a, run.b = current(t, apiA, idA), current(t, apiB, idB)

		for _, im := range []*dto.Import{&run.a, &run.b} {
			require.GreaterOrEqual(t, im.Searchable, previous[im.ID], "searchable went down on %s", im.Platform)

			previous[im.ID] = im.Searchable
		}

		if run.liveID == "" && run.a.Searchable >= laneLiveAt {
			run.liveID = l.saveLive(types.WithUserID(ctx, userA), t, env)
		}

		if run.a.Status == "done" && run.b.Status == "done" {
			break
		}
	}

	require.NotEmpty(t, run.liveID, "the live save never fired: A stayed under %d searchable", laneLiveAt)

	return run
}

func assertTotals(t *testing.T, run laneRun) {
	t.Helper()

	assert.Equal(t, "done", run.a.Status, "A: %+v", run.a)
	assert.Equal(t, laneCaptioned+laneBare, run.a.Total)
	assert.Equal(t, laneCaptioned+laneBare-laneBlocked-laneGone, run.a.Searchable)
	assert.Equal(t, laneBlocked+laneGone, run.a.Failed)
	assert.Zero(t, run.a.Waiting)

	assert.Equal(t, "done", run.b.Status, "B: %+v", run.b)
	assert.Equal(t, laneTikTokSize, run.b.Total)
	assert.Equal(t, laneTikTokSize, run.b.Searchable)
}

func assertFailures(t *testing.T, rows []itemRow) {
	t.Helper()

	byURL := lo.KeyBy(rows, func(r itemRow) string { return r.URL })

	for i := 1; i <= laneBlocked; i++ {
		row := byURL[fmt.Sprintf("https://instagram.com/p/BLOCK%02d", i)]
		assert.Equal(t, "blocked", row.Status, "BLOCK%02d", i)
		assert.Equal(t, 3, row.Attempts, "BLOCK%02d", i)
	}

	for i := 1; i <= laneGone; i++ {
		row := byURL[fmt.Sprintf("https://instagram.com/p/GONE%02d", i)]
		assert.Equal(t, "failed", row.Status, "GONE%02d", i)
		assert.Equal(t, string(fetch.ErrGone), row.Error, "GONE%02d", i)
	}
}

func assertOrder(t *testing.T, order []string, rows []itemRow, userA, userB uuid.UUID, liveID string) {
	t.Helper()

	positions := func(owner uuid.UUID) []int {
		return lo.FilterMap(order, func(id string, i int) (int, bool) {
			return i, lo.ContainsBy(rows, func(r itemRow) bool { return r.ID == id && r.UserID == owner && r.ID != liveID })
		})
	}
	aAt, bAt := positions(userA), positions(userB)

	liveAt := lo.IndexOf(order, liveID)
	require.GreaterOrEqual(t, liveAt, 0, "the live item was never processed")
	assert.GreaterOrEqual(t, lo.CountBy(aAt, func(p int) bool { return p > liveAt }), 100, "the live item must jump ahead of at least 100 of A's items")

	require.Len(t, aAt, laneCaptioned+laneBare-laneBlocked-laneGone)
	require.NotEmpty(t, bAt)
	assert.Less(t, bAt[0], aAt[99], "B's first item must be processed before A's 100th")
}

func TestLaneDone300LinkImport(t *testing.T) {
	env := testdb.New(t)
	ctx := t.Context()

	userA, userB := env.NewUser(t), env.NewUser(t)
	stack := startLane(t, env, []uuid.UUID{userA.ID, userB.ID})
	apiA, apiB := importsAPI(t, stack.svc, userA.ID), importsAPI(t, stack.svc, userB.ID)

	importA := upload(t, apiA, laneInstagram, "instagram-saved.zip", instagramExport(t))
	importB := upload(t, apiB, laneTikTok, "tiktok-favorites.zip", tiktokExportZip(t))

	assert.Equal(t, laneInstagram, importA.Platform)
	assert.Equal(t, laneTikTok, importB.Platform)

	run := stack.await(ctx, t, env, userA.ID, apiA, apiB, importA.ID, importB.ID)

	assertTotals(t, run)

	rows := itemsOf(ctx, t, env.Owner, userA.ID, userB.ID)

	assertFailures(t, rows)
	assertOrder(t, stack.process.processed(), rows, userA.ID, userB.ID, run.liveID)

	require.NoError(t, stack.an.Close())

	users := []string{userA.ID.String(), userB.ID.String()}
	finished := lo.Filter(stack.ph.named("import_finished"), func(e sentEvent, _ int) bool { return lo.Contains(users, e.DistinctID) })
	assert.ElementsMatch(t,
		[]eventProps{{Platform: laneInstagram, Count: laneCaptioned + laneBare, Failed: laneBlocked + laneGone}, {Platform: laneTikTok, Count: laneTikTokSize}},
		lo.Map(finished, func(e sentEvent, _ int) eventProps { return e.Properties }))
}

func laneImport(i domain.Import) dto.Import {
	return dto.Import{
		ID: dto.ImportID(i.ID), Platform: i.Platform, Format: i.Format, Filename: i.Filename, Status: i.Status,
		Total: i.Total, Searchable: i.Searchable, Waiting: i.Waiting(), Failed: i.Failed, Error: i.Error,
		CreatedAt: i.CreatedAt, FinishedAt: i.FinishedAt,
	}
}
