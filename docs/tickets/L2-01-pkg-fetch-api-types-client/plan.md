# L2-01: `pkg/fetch` API types, client, server skeleton Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** `pkg/fetch` API types, client, server skeleton

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-2-fetcher-import.md](../../plans/lane-2-fetcher-import.md) ("Global Constraints" apply to this ticket).

---

### L2-01: `pkg/fetch` API types, client, server skeleton
Depends on: A-GATE · Blocks: L2-02, L2-13a · Parallel with: L2-07, L2-08 · Size: 1.5 h · Features: F02

**Files** Create `server/pkg/fetch/{api.go,client.go,server.go,run.go,module.go,README.md,server_test.go,client_test.go,run_test.go}`.

**Interfaces:**

```go
type Config struct { ServiceURL, ProxyURL, MediaDir string; Tools Tools }
type Tools struct { YtDlp, FFmpeg, FFprobe string; Run func(ctx context.Context, name string, args ...string) (stdout, stderr []byte, err error) } // Run nil → ExecRun
// ExecRun: exec.CommandContext, Stdout/Stderr into bytes.Buffers, cmd.WaitDelay = 1 s; returns both buffers even on error
// (stdout is what the tool printed before it failed or was killed); when ctx is done, err = ctx.Err().
func ExecRun(ctx context.Context, name string, args ...string) (stdout, stderr []byte, err error)
const (WantMetadata = "metadata"; WantMedia = "media")
type FetchRequest  struct { URL, Want string; ItemID string `json:"item_id"` } // ItemID must match ^[0-9a-f]{8}-…-[0-9a-f]{12}$ (it's the media dir key)
type FetchResponse struct { FinalURL string `json:"final_url"`; Platform string; Kind string // video|image|text|page
    Entries []json.RawMessage `json:"entries"` // yt-dlp --dump-json objects in display order, ≤20, trimmed (L2-03); mapped only by the adapter (L2-16)
    Page *Page `json:"page,omitempty"`        // readability metadata (L2-02); set whenever the page was read
    DurationSeconds int `json:"duration_seconds"`
    PageText string `json:"page_text"`; AudioFile string `json:"audio_file"`; FrameFiles []string `json:"frame_files"`
    Blocked bool `json:"blocked"`; BlockReason string `json:"block_reason"`; Error string `json:"error"` }
type Page struct { Title, Byline, Excerpt, SiteName, Language, ImageURL string // snake_case JSON tags
    PublishedAt *time.Time `json:"published_at,omitempty"`; ModifiedAt *time.Time `json:"modified_at,omitempty"`; TextPartial bool `json:"text_partial"` }
type CaptionRequest  struct { URL string `json:"url"`; ItemID string `json:"item_id"` }
type CaptionResponse struct { Text string `json:"text"`; Error string `json:"error,omitempty"` }
type PrepareRequest  struct { ItemID string `json:"item_id"` }
type PrepareResponse struct { DurationSeconds int `json:"duration_seconds"`; Truncated bool `json:"truncated"`; Error string `json:"error,omitempty"` }
type ResolveRequest  struct { URL string `json:"url"` }
type ResolveResponse struct { FinalURL string `json:"final_url"`; Error string `json:"error,omitempty"` }
// Target: what the server needs to know about a URL; supplied by the caller (internal/service/fetcher), so pkg/fetch stays platform-free.
type Target struct { Platform string; HasMedia bool; Extractors []string; Blocked func(stderr string) bool }
type Resolver interface { Target(rawURL string) (Target, error); Final(location string) bool } // Final: stop following redirects here
func NewClient(c Config) *Client
// Each method wraps ctx in context.WithTimeout(callTimeout(path, want)); callers set no timeout.
func callTimeout(path, want string) time.Duration // /fetch metadata 60s, /fetch media 200s, /prepare 90s, /resolve 30s, /caption 30s
func (c *Client) Fetch(ctx context.Context, r FetchRequest) (FetchResponse, error)     // error only for transport, 400, 5xx
func (c *Client) Prepare(ctx context.Context, r PrepareRequest) (PrepareResponse, error)
func (c *Client) Resolve(ctx context.Context, r ResolveRequest) (ResolveResponse, error)
func (c *Client) Caption(ctx context.Context, r CaptionRequest) (CaptionResponse, error)
func NewServer(c Config, r Resolver) *Server
func (s *Server) Handler() http.Handler // POST /fetch, /prepare, /resolve, /caption; GET /healthz
func Module() fx.Option { return fx.Module("fetch", fx.Provide(NewClient)) } // client side; needs a Config in the graph
```

- Error codes: `invalid_url`, `unsupported`, `gone`, `private`, `too_large`, `no_text`, `timeout`, `fetch_failed`, `unsupported_media`. Block reasons: `platform_block` (from `Target.Blocked`) and `rate_limited` (HTTP 429).
- Status codes:
  - 200 carries every classified outcome.
  - 400 for bad JSON, a bad `want` or `item_id`, or when `Resolver.Target` errors (L2-04: A-08's `Registry.Parse` refuses a non-http(s) scheme, no host, over 2048 characters, an IP literal or `localhost`; the resolver also refuses `*.localhost`).
  - 503 `busy`: the four POST routes share one 4-slot semaphore (a buffered channel of 4), taken with a non-blocking send before the body is read; `/healthz` takes no slot.
  - 422 when `/prepare` refuses the input.
- Skeleton behaviour: each POST route validates its request, `/fetch` and `/resolve` call `Resolver.Target`, then answers 501 `{"error":"not_implemented"}` (the client treats it as a 5xx error). L2-02 replaces the `/fetch` page path and `/resolve`; L2-03 the `/fetch` media path, `/prepare` and `/caption`.
- `README.md` covers what the block does, its HTTP API, the security model (proxy-only, extractor allowlist, ffmpeg whitelists) and how to run it outside snipple.

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR) (a fake `Resolver`):
  - `TestServerRejectsBadRequests`: `want:"x"` → 400; `item_id:"../../etc"` → 400; a `Resolver` error → 400 `invalid_url`; a 20 KB body → 400.
  - `TestServerBusy`: with a `Resolver` whose `Target` blocks on a channel, 4 concurrent `/fetch` calls hold the slots, a fifth `/fetch` → 503 `busy` and a fifth `/caption` → 503 `busy`; `/healthz` → 200 meanwhile. After the channel closes, the 4 calls answer 501.
  - `TestHealthz` → 200 `{"ok":true}`.
  - `TestClientMapsStatuses`: 200 → decoded; 422 on prepare → `Error:"unsupported_media"` with a nil error; 502 → error.
  - `TestClientTimeouts`: `callTimeout` table: (`/fetch`, `metadata`) 60 s, (`/fetch`, `media`) 200 s, (`/prepare`, "") 90 s, (`/resolve`, "") 30 s, (`/caption`, "") 30 s. Each client method uses `callTimeout` (the table is the contract; no test waits 60 s).
  - `TestExecRunKeepsOutput`: `ExecRun(ctx, "sh", "-c", "echo out; echo err >&2; exit 3")` → stdout `"out\n"`, stderr `"err\n"`, an `*exec.ExitError`. With a 200 ms ctx, `ExecRun(ctx, "sh", "-c", "echo out; exec sleep 5")` → stdout `"out\n"`, `errors.Is(err, context.DeadlineExceeded)`, returned in under 2 s.
  - `TestEntriesPassThrough`: an entry `{"id":"7253412088251534594","uploader_id":6582536342634676230}` reaches the client byte for byte.
  - `TestNoSnippleImports`: `go list -deps ./pkg/fetch` contains no `github.com/omkar273/snipple/server/internal` or `/pkg/sources`.
- [ ] Step 2: `cd server && go test ./pkg/fetch/` → FAIL. **Step 3:** Implement. **Step 4:** PASS.

**Done when:** `cd server && go test ./pkg/fetch/ -run 'Server|Client|Healthz|NoSnipple|EntriesPassThrough|ExecRun' -count=1` → `ok`.
