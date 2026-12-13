---
id: L6-11
title: "Lane done check"
lane: lane-6-find-resurface
size_h: 1.0
waits_for: [L6-02b, L6-03, L6-04, L6-06, L6-09b, L6-09c]
blocks: [C-02]
features: []
---

# L6-11: Lane done check

## Why

Before Lane 6 merges into the checkpoint, the team needs proof that the roadmap's promises hold end to end with fakes for the other lanes: MCP search, Ask with citations, digests and reminders that fire, and public folders that show only safe fields. This ticket runs those checks; it writes no feature code.

## What it must do

- "claude.ai and ChatGPT search saves over MCP": `go test ./pkg/mcpgw/` and the `MCPSearchSaves|MCPRejectsNonUserToken|ProtectedResourceMetadata` tests in `internal/service/mcp`. On S1 no-go also run `-run Token`.
- "Ask cites items": `AskCitesItems|AskFallsBack|AskOverQuota` in `internal/service/ask`.
- "Digest and reminders fire": `go test ./pkg/notifications/fcm/` and `DigestFiresEndToEnd|SendReminderDelivers` in `internal/service/resurface`.
- Hostile input: `AskHostileInput` in `internal/service/ask` and `MCPBadInput` in `internal/service/mcp` (a NUL-only question or query → 200 or 0 hits).
- "A public folder shows title, summary, note and link only": `-run PublicPage` in `internal/service/public`.
- Lane-wide: all lane packages and `TestModesResolve` in `./cmd/snipple/` (not the whole package: `TestWorkerPeriodicKinds` stays red until every lane merges, and C-01/C-02 run it); every `Isolation|Archived` test in `./internal/...`; A-09's `RLS|SecurityDefiner|Anon|PublicView|QueriesFilterArchived`; `golangci-lint` on the lane's packages. Exact command in the plan.
- Local stack (`bun run up`; A-10's Compose publishes only Caddy on 80/443, so the checks use `https://localhost` with `curl -k`):
  - `GET /.well-known/oauth-protected-resource/mcp` → JSON with `authorization_servers`;
  - `POST /mcp` without a token → 401 with `WWW-Authenticate: Bearer resource_metadata=…`;
  - `GET /c/aaaaaaaaaaaaaaaaaaaaaaaaaa` → 404.
- L6-10 is not in `waits_for` because it runs only on S1 no-go. On no-go, also wait for L6-10 and run its `Token` tests; on go, skip it.

## Gives

Nothing other tickets use. A green run is Lane 6's "done when" for C-01.

## Uses

- Every Lane 6 ticket: L6-01, L6-02a, L6-02b, L6-03, L6-04, L6-05, L6-06, L6-07, L6-08a, L6-08b, L6-09a, L6-09b, L6-09c, and L6-10 on no-go.
- `bun run up` and the local stack (A-10); A-09's isolation tests.

## Out of scope

Checks that need other lanes or real accounts, done in C-01/C-03 instead:
- real claude.ai and ChatGPT connectors through the consent page (L4B-11);
- real FCM delivery on a phone, the digest deep link and `opened_at`; the Telegram digest through Lane 3's real sender;
- `/remind 1` from Telegram (L3-06);
- Ask against Lane 1's real hybrid search and the Gateway model.

## Done when

Every command in the plan prints `ok` or the stated status.

## Read first

- Lane overview: [docs/plans/lane-6-find-resurface.md](../../plans/lane-6-find-resurface.md) ("Review Focus", "Feature coverage")
- Plan: [plan.md](plan.md)
- [docs/roadmap.md](../../roadmap.md): "Phase B: parallel lanes (day 1 afternoon to day 2 midday)", "Checkpoint C-01 (end of day 1)".
- [docs/architecture.md](../../architecture.md): "Tenant isolation (applies to every component)".
