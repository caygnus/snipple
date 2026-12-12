---
id: A-08
title: "Platform sources core (`pkg/sources`)"
lane: phase-a-foundation
size_h: 1.25
waits_for: [A-01]
blocks: [A-03, A-14]
features: []
---

# A-08: Platform sources core (`pkg/sources`)

## Why

Every way into Snipple (app, extension, Telegram, imports) must agree on which platform a URL belongs to and on one dedupe key. This block holds the one `SavedPost` format and the URL rules for the seven built-in platforms, with no Snipple types inside, so Lanes 1, 2 and 3 agree from hour 4.

## What it must do

- `SavedPost` and its parts are the single owner of the format's field list (architecture "Platform-neutral data layer", decision 45): the plan's field table, with `snake_case` JSON tags and Huma tags carrying every limit. A-03 generates the OpenAPI schema and `api/schemas/saved-post.v1.json` from this Go type and never restates the fields.
- `Format = "snipple.post.v1"`, plus known kind constants.
- The rules from `docs/research/savedpost-shape.md` section 4 go in the doc comments.
- `Info.HasMedia` is false for text-first sources (`web`, `linkedin`), so core never names a platform.
- The registry matches the first adapter whose `Match` is true, with `web` last as the catch-all.
- `Parse` refuses non-http(s) URLs, a missing host, length over 2048, IP-literal hosts and `localhost`.
- `Normalize` fills `Platform` from the URL. It keeps an unknown but valid slug (with `web` rules) and rejects a bad slug.
- URL rules, after stripping `www.`, `m.`, `mobile.`:
  - youtube → `https://youtube.com/watch?v=<id>`.
  - instagram → `https://instagram.com/p/<code>`. A code over 28 characters loses its last 28.
  - tiktok → `https://tiktok.com/video/<id>`. `vm.`/`vt.` links set `NeedsResolve`.
  - x → `https://x.com/i/status/<id>`.
  - reddit → `t3_<id>` / `t1_<cid>` ids.
  - linkedin → `urn:li:activity:<n>` and the `ugcPost`/`share` URN shortcut.
  - web: lowercase host, drop the fragment, the tracking params and the trailing slash, sort the rest.
- Each adapter has an `icon.svg`.
- `sources.Module` builds the registry from `sources.Config{YouTubeAPIKey}`. The block never reads Snipple config.
- Port the cases in `tests/test_urls.py` plus the plan's table.

## Gives

- `sources.SavedPost`, `Author`, `MediaHint`, `CaptionTrack`, `LinkCard`, `PostRef`, `sources.Format`, the `Kind*` constants.
- `sources.Info`, `sources.Adapter`; optional `ExportParser`, `MetadataSource`, `FetchPolicy`, `FetchMapper`; `sources.ErrNoMetadata`.
- `sources.Registry`: `NewRegistry`, `Lookup`, `All`, `Parse`; `sources.Ref`.
- `sources.Normalize(p SavedPost, r *Registry) (SavedPost, Ref, error)`; `sources.Config`, `sources.Module`.
- Adapters `pkg/sources/{instagram,tiktok,youtube,linkedin,x,reddit,web}` with their URL rules and icons.

## Uses

- Repo skeleton and depguard rules from A-01.
- The `SavedPost` shape in docs/architecture.md "Platform-neutral data layer" (decision 45) and the limits in `docs/research/savedpost-shape.md`. A-03 imports this type.
- `savebench/urls.py` and `tests/test_urls.py` (Python prototype).

## Out of scope

- `ExportParser`: L2-08. `FetchPolicy`: L2-04. `FetchMapper`: L2-16. `MetadataSource`: L7-12.
- Resolving TikTok short links through the fetcher: Lane 2.
- Writing the JSON Schema file: A-03.

## Done when

`go test ./pkg/sources/...` passes and `golangci-lint run ./pkg/...` reports no depguard violation.

## Read first

- Lane overview: [docs/plans/phase-a-foundation.md](../../plans/phase-a-foundation.md)
- Plan: [plan.md](plan.md)
- Architecture: [docs/architecture.md](../../architecture.md) sections "Platform-neutral data layer", "Blocks and layers"; decisions 33, 34, 45.
- [docs/research/savedpost-shape.md](../../research/savedpost-shape.md) sections 3-4; [docs/research/instagram-export.md](../../research/instagram-export.md).
