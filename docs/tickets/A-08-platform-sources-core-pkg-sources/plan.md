# A-08: Platform sources core (`pkg/sources`) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Platform sources core (`pkg/sources`)

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/phase-a-foundation.md](../../plans/phase-a-foundation.md) ("Global Constraints" apply to this ticket).

---

### A-08: Platform sources core (`pkg/sources`)

Depends on: A-01 · Blocks: A-03, A-14 · Parallel with: A-02, A-04, A-05, A-06 · Size: 1.25 h

The platform-neutral data layer (architecture decision 34). Phase A writes the core and the URL part of each built-in adapter, because Lane 1 (`createItem`), Lane 2 (imports) and Lane 3 (Telegram) must agree on platforms and dedupe keys from hour 4. Lane 2 later adds each adapter's `ExportParser`, `MetadataSource` and `FetchPolicy`. The canonical rules port `savebench/urls.py` plus the architecture's per-platform rules.

**Files:** Create `server/pkg/sources/{sources.go,registry.go,parse.go,module.go,README.md,sources_test.go}` and, per adapter, `server/pkg/sources/<slug>/{adapter.go,icon.svg,adapter_test.go}` for `instagram`, `tiktok`, `youtube`, `linkedin`, `x`, `reddit`, `web`.

**Interfaces (block; no Snipple types):**
- `type SavedPost struct`, plus `Author`, `MediaHint`, `CaptionTrack`, `LinkCard` and `PostRef` (D43). This package is the single owner of the field list (shape from architecture.md "Platform-neutral data layer", decision 45): A-03 generates the OpenAPI schema and `api/schemas/saved-post.v1.json` from these Go types with Huma and never restates them. JSON tags `snake_case` exactly as below; `?` = optional (`omitempty`, pointer or zero value), so only `url` is required; Huma schema tags (`maxLength`, `maxItems`, `minimum`, `pattern`, `enum`, `format`) carry every limit; `const Format = "snipple.post.v1"`; known kinds as constants (`KindPost`, `KindComment`, `KindArticle`, `KindVideo`, `KindImage`, `KindAudio`, `KindDocument`, `KindLink`, `KindText`). The rules in `docs/research/savedpost-shape.md` section 4 go in the type's doc comment and the schema `description`s (README D43).

```
Slug         = string, pattern ^[a-z][a-z0-9_-]{0,29}$ (open; for kind and subtype)
Author       {id? (≤200, the platform's stable account id), name? (≤300), handle? (≤100), url? (≤2048), avatar_url? (≤2048)}
MediaHint    {kind: video|audio|image|document, url (≤2048), id? (≤200), alt? (≤2000), mime_type? (≤100),
              width?, height? (int ≥1), duration? (number ≥0, seconds), thumbnail_url? (≤2048)}
CaptionTrack {url (≤2048), language? (≤35, BCP 47), auto?: bool}
LinkCard     {url (≤2048), title? (≤500), description? (≤2000), image_url? (≤2048)}
PostRef      = SavedPost without quote, in_reply_to, collections, note, saved_at (one level of nesting only)
SavedPost    {url (≤2048), platform? (pattern ^[a-z0-9][a-z0-9-]{0,39}$), external_id? (string ≤200), kind?: Slug, subtype?: Slug,
              title? (≤500), text? (≤200000), text_partial?: bool, summary? (≤2000), language? (≤35, BCP 47),
              tags?: string[] (≤50, each ≤100, no '#'), author?: Author, community? (≤200), site_name? (≤200),
              published_at?, edited_at?, saved_at? (date-time, RFC 3339), sensitive?: bool, note? (≤5000, same as updateItem),
              collections?: string[] (≤20, each ≤100), media?: MediaHint[] (≤20, display order),
              transcript? (≤200000), captions?: CaptionTrack[] (≤10), card?: LinkCard, quote?: PostRef, in_reply_to?: PostRef,
              extra?: object}
```

  Go field names: `URL`, `Platform`, `ExternalID`, `Kind`, `Subtype`, `Title`, `Text`, `TextPartial`, `Summary`, `Language`, `Tags`, `Author *Author`, `Community`, `SiteName`, `PublishedAt`, `EditedAt`, `SavedAt *time.Time` (all three times `*time.Time`), `Sensitive`, `Note`, `Collections []string`, `Media []MediaHint`, `Transcript`, `Captions []CaptionTrack`, `Card *LinkCard`, `Quote *PostRef`, `InReplyTo *PostRef`, `Extra map[string]any`. Test `TestSavedPostJSONNames` (marshal a fully filled `SavedPost`: the top-level keys are exactly the `snake_case` names above; an empty `SavedPost{URL: "https://example.com/a"}` marshals to `{"url":"https://example.com/a"}`).
- `type Info struct{ Slug, Name string; Icon []byte; HasMedia bool }` (`HasMedia` false for text-first sources such as `web` and `linkedin`, so core can skip media fetching without naming a platform).
- `type Adapter interface{ Info() Info; Match(u *url.URL) bool; Canonical(u *url.URL) (externalID, canonical string, needsResolve bool, err error) }`.
- Optional capabilities (Lane 2 implements `ExportParser`, `FetchMapper` and `FetchPolicy`; Lane 7 implements `MetadataSource` for YouTube, TikTok and Reddit, D45): `ExportParser{ Detect(name string, head []byte) bool; Parse(ctx context.Context, files fs.FS, emit func(SavedPost) error) error }`, `MetadataSource{ Lookup(ctx context.Context, hc *http.Client, posts []SavedPost) ([]SavedPost, error) }` (batched; YouTube ≤50; returns `sources.ErrNoMetadata` when it can't help, so the worker falls back to the fetcher without naming a platform), `FetchPolicy{ Pace() (min, max time.Duration); Blocked(stderr string) bool; Extractors() []string }`, `FetchMapper{ MapFetch(base SavedPost, entries []json.RawMessage) (SavedPost, error) }` (D43: yt-dlp fields mean different things per extractor, so the mapping is adapter knowledge; Lane 2 L2-16 implements it per adapter).
- `type Registry`: `NewRegistry(adapters ...Adapter) *Registry`; `Lookup(slug string) (Adapter, bool)`; `All() []Info`; `Parse(raw string) (Ref, error)` with `type Ref struct{ Original, Canonical, Platform, ExternalID string; NeedsResolve bool }`: matches the first adapter whose `Match` is true, `web` last as the catch-all. Errors: not http/https, no host, longer than 2048, host an IP literal or `localhost` (the egress proxy re-checks at connect time).
- `Normalize(p SavedPost, r *Registry) (SavedPost, Ref, error)`: fills `Platform` from the URL when empty, keeps a given unknown slug (decision 34: accepted) with `web`'s canonical rules, validates the slug pattern.
- `sources.Module` (fx) provides `*Registry` with the seven built-ins, built from a `sources.Config{YouTubeAPIKey string}` that `internal/app` supplies from `youtube.api_key` (blocks never read Snipple config).
- Adapter URL rules (hosts after stripping `www.`, `m.`, `mobile.`):
  - `youtube` (`youtube.com`, `youtu.be`, `music.youtube.com`): `youtu.be/<id>`, `watch?v=<id>`, `shorts/<id>`, `live/<id>`, `embed/<id>` → `https://youtube.com/watch?v=<id>`, external id `<id>`; `HasMedia` true.
  - `instagram` (`instagram.com`): `/(p|reel|reels|tv)/<code>` → `https://instagram.com/p/<code>`; when `len(code) > 28`, keep the first `len(code)-28` characters (export share suffix, `docs/research/instagram-export.md`); `Original` stays verbatim for opening; `HasMedia` true.
  - `tiktok` (`tiktok.com`, `vm.tiktok.com`, `vt.tiktok.com`, `tiktokv.com`): `/@<user>/video/<id>` and `tiktokv.com/…/video/<id>` → `https://tiktok.com/video/<id>`; `vm.`/`vt.` → `needsResolve`, canonical = the short link (Lane 2 resolves through the fetcher and re-parses); `HasMedia` true.
  - `x` (`x.com`, `twitter.com`): `/<user>/status/<id>` → `https://x.com/i/status/<id>`; `HasMedia` true.
  - `reddit` (`reddit.com`, `old.reddit.com`, `redd.it`): `/r/<sub>/comments/<id>/…`, `redd.it/<id>` → `https://reddit.com/comments/<id>`, external id `t3_<id>`; a comment permalink `/r/<sub>/comments/<id>/<slug>/<cid>/` → `https://reddit.com/comments/<id>/_/<cid>`, external id `t1_<cid>`; `HasMedia` true.
  - `linkedin` (`linkedin.com`; `HasMedia` false): `/feed/update/urn:li:activity:<n>` and `/posts/<slug>-activity-<n>-<x>` → `https://linkedin.com/feed/update/urn:li:activity:<n>`, external id `urn:li:activity:<n>`; `/feed/update/urn:li:(ugcPost|share):<n>` → that URN as external id and `https://linkedin.com/feed/update/<urn>` as canonical (shortcut in savedpost-shape.md rule 1); other LinkedIn URLs use the `web` rules.
  - `web` (everything else): lowercase host, drop fragment, drop `utm_*`, `fbclid`, `gclid`, `igsh`, `si`, `ref` params, drop trailing slash, sort remaining params; `HasMedia` false.

- [ ] **Step 1: Failing tests:** `TestParse` (table, in `sources_test.go`): the cases in `tests/test_urls.py`; `https://youtu.be/abc123?si=x` → `https://youtube.com/watch?v=abc123`, external id `abc123`; `https://www.youtube.com/shorts/abc123` → same; `https://www.instagram.com/reel/C1a2B3c4D5e/?igsh=zz` → `https://instagram.com/p/C1a2B3c4D5e`; an Instagram code of 11 + 28 characters → first 11; `https://vm.tiktok.com/ZMabc/` → `NeedsResolve`; `https://www.tiktok.com/@u/video/123` → `https://tiktok.com/video/123`; `https://twitter.com/u/status/123?s=20` → `https://x.com/i/status/123`; `https://old.reddit.com/r/golang/comments/abc/title/` → `https://reddit.com/comments/abc`, external id `t3_abc`; `https://www.reddit.com/r/golang/comments/abc/title/def/` → `https://reddit.com/comments/abc/_/def`, external id `t1_def`; `https://www.linkedin.com/posts/jane_go-activity-7123456789012345678-AbCd` → external id `urn:li:activity:7123456789012345678`; `https://www.tiktok.com/@u/video/7253412088251534594` → external id the string `7253412088251534594`; `http://127.0.0.1/x`, `file:///etc/passwd`, `javascript:alert(1)`, `http://localhost:8080` → error. `TestNormalizeUnknownSlug` (`{url: "https://forum.example/t/1", platform: "my-forum"}` keeps `my-forum`; `platform: "Bad Slug"` → error). `TestRegistryAllHasIcons` (seven `Info`s, each with a non-empty SVG). `TestSavedPostJSONNames` (above). Per adapter, `adapter_test.go` repeats that adapter's rows.
- [ ] **Step 2:** FAIL. **Step 3:** Implement with `net/url`. **Step 4:** PASS.

**Done when:** `go test ./pkg/sources/...` passes and `golangci-lint run ./pkg/...` reports no depguard violation.
