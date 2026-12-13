# L2-04: Adapters' `FetchPolicy` and `fetcher.ServerModule` Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Adapters' `FetchPolicy` and `fetcher.ServerModule`

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-2-fetcher-import.md](../../plans/lane-2-fetcher-import.md) ("Global Constraints" apply to this ticket).

---

### L2-04: Adapters' `FetchPolicy` and `fetcher.ServerModule`
Depends on: L2-03 · Blocks: L2-05 · Parallel with: L2-07…L2-11 · Size: 1 h · Features: F02

**Files** Create `server/pkg/sources/{instagram,tiktok,youtube,x,reddit}/policy.go` and `policy_test.go`, and `server/internal/service/fetcher/{server.go,server_test.go,target.go,target_test.go}`. Modify `server/internal/app/services.go`.

**Interfaces:**
- `FetchPolicy` on each video adapter (A-08 interface: `Pace() (min, max time.Duration); Blocked(stderr string) bool; Extractors() []string`):

| Adapter | Pace | Blocked substrings | Extractors |
|---|---|---|---|
| instagram | 20 s, 45 s | `empty media response`, `rate-limit for accessing posts anonymously` | `instagram.*` |
| tiktok | 3 s, 8 s | — | `tiktok.*`, `vm\.tiktok` |
| youtube | 3 s, 8 s | `Sign in to confirm you` | `youtube` |
| x | 3 s, 8 s | — | `twitter` |
| reddit | 3 s, 8 s | — | `reddit` |

  `Blocked` lower-cases both sides: `strings.Contains(strings.ToLower(stderr), strings.ToLower(sub))`. `linkedin` and `web` have no `FetchPolicy`: page text only, unpaced. L2-06 checks the extractor names against the pinned binary.
- `internal/service/fetcher.registryResolver{reg *sources.Registry}` implements `fetch.Resolver`:
  - `Target(raw)` first refuses a host ending `.localhost` (`strings.HasSuffix(strings.ToLower(u.Hostname()), ".localhost")`), then `reg.Parse(raw)`, whose A-08 errors (scheme not http/https, no host, over 2048 characters, IP literal, `localhost`) come back unchanged → adapter → `fetch.Target{Platform: slug, HasMedia: info.HasMedia, Extractors, Blocked}`. The last two come only when the adapter implements `FetchPolicy`, found by type assertion.
  - `Final(loc)` → `reg.Parse(loc)` succeeds and `!NeedsResolve`.
- `newFetchConfig(cfg *config.Configuration) fetch.Config` → `{ServiceURL: cfg.Fetcher.URL, ProxyURL: cfg.Fetcher.EgressProxyURL, MediaDir: cfg.Media.Dir, Tools: {YtDlp: "/usr/local/bin/yt-dlp", FFmpeg: "/opt/ffmpeg/bin/ffmpeg", FFprobe: "/opt/ffmpeg/bin/ffprobe", Run: fetch.ExecRun}}`. The paths are constants matching L2-05's image; the fetcher mode reads no other config.
- `fetcher.ServerModule`: `fx.Provide(newFetchConfig, registryResolver, fetch.NewServer)`, plus an `http.Server` on `:FETCHER_PORT` (`ReadHeaderTimeout` 5 s, `WriteTimeout` 200 s) wrapped in `logRequests(h http.Handler, logger *zap.Logger) http.Handler`, which logs `fetcher_request` {`route` (`r.URL.Path`), `status`, `duration_ms`} and nothing else (no URL from the body, no query). It uses `media.Module()` and `builtin.Module()` (`pkg/sources/builtin`, which provides `*sources.Registry` via `builtin.NewRegistry(cfg sources.Config)`) from the fetcher mode.

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR):
  - `TestPolicies` (in each adapter's `policy_test.go`): the table above; Instagram's `Blocked("ERROR: Instagram sent an empty media response…")` and `Blocked("ERROR: EMPTY MEDIA RESPONSE")` are both true.
  - `TestResolverTargets`: an instagram URL → `HasMedia` true and `Extractors ["instagram.*"]`; a linkedin URL → `HasMedia` false and no extractors; `https://vm.tiktok.com/ZM/` with `Final("https://www.tiktok.com/@u/video/1")` true. Each of these errors: `http://127.0.0.1/`, `http://[::1]/`, `http://localhost/`, `http://a.localhost/`, `http://A.LOCALHOST/`, `file:///etc/passwd`, `javascript:alert(1)`, `gopher://example.com/`, and `https://example.com/` padded to 2049 characters.
  - `TestFetcherRequestLog`: `logRequests` around `fetch.NewServer(...).Handler()` with a zap observer; `GET /healthz` → one `fetcher_request` entry with `route "/healthz"`, `status 200` and a `duration_ms` field, and exactly those three fields.
  - A-07's `TestModesResolve` passes for `fetcher`.
- [ ] Step 2: FAIL. **Step 3:** Implement. **Step 4:** PASS.

**Done when:** `cd server && go test ./pkg/sources/... ./internal/service/fetcher/ ./cmd/... -run 'Policies|ResolverTargets|FetcherRequestLog|ModesResolve' -count=1` → `ok`.
