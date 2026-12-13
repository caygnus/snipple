# L6-11: Lane done check Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Lane done check

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-6-find-resurface.md](../../plans/lane-6-find-resurface.md) ("Global Constraints" apply to this ticket).

---

### L6-11: Lane done check
Depends on: L6-02b, L6-03, L6-04, L6-06, L6-09b, L6-09c (and L6-10 on S1 no-go only, so it is not in the front-matter) · Size: 1 h

Roadmap done-when, end to end with fakes for other lanes:

- [ ] **"claude.ai and ChatGPT search saves over MCP"**: `go test ./pkg/mcpgw/ -count=1 && go test ./internal/service/mcp/ -run 'MCPSearchSaves|MCPRejectsNonUserToken|ProtectedResourceMetadata' -count=1`. This drives a real go-sdk client over streamable HTTP through `pkg/mcpgw`, with an OAuth-shaped token (`client_id`) verified by `pkg/authjwt` against an `httptest` JWKS. On no-go, also run `-run Token`.
- [ ] **"Ask cites items"**: `go test ./internal/service/ask/ -run 'AskCitesItems|AskFallsBack|AskOverQuota' -count=1`.
- [ ] **"digest and reminders fire"**: `go test ./pkg/notifications/fcm/ -count=1 && go test ./internal/service/resurface/ -run 'DigestFiresEndToEnd|SendReminderDelivers' -count=1`.
- [ ] **"a public folder shows title, summary, note and link only"**: `go test ./internal/service/public/ -run PublicPage -count=1`.
- [ ] Hostile input: `go test ./internal/service/ask/ -run AskHostileInput -count=1 && go test ./internal/service/mcp/ -run MCPBadInput -count=1`.
- [ ] Lane-wide (paths spelled out, no shell brace expansion): `cd server && go test ./pkg/mcpgw/ ./pkg/notifications/fcm/ ./internal/service/mcp/... ./internal/service/ask/... ./internal/service/resurface/... ./internal/service/collections/... ./internal/service/public/... -count=1 && go test ./cmd/snipple/ -run TestModesResolve -count=1 && go test ./internal/... -run 'Isolation|Archived' -count=1 && go test ./internal/db/ -run 'RLS|SecurityDefiner|Anon|PublicView|QueriesFilterArchived' -count=1 && golangci-lint run ./pkg/mcpgw/... ./pkg/notifications/... ./internal/service/mcp/... ./internal/service/ask/... ./internal/service/resurface/... ./internal/service/collections/... ./internal/service/public/...`. `TestWorkerPeriodicKinds` is left out: it stays red until every lane merges (C-01 and C-02 run it).
- [ ] Local stack (`bun run up` with `SITE_DOMAIN=localhost`; A-10's Compose publishes only Caddy on 80/443, and `api:8080` is on an internal network):
  - `curl -sk https://localhost/.well-known/oauth-protected-resource/mcp` → JSON with `authorization_servers`.
  - `curl -sik https://localhost/mcp -X POST -d '{}'` → `401` with `WWW-Authenticate: Bearer resource_metadata=…`.
  - `curl -sik https://localhost/c/aaaaaaaaaaaaaaaaaaaaaaaaaa` → `404`.

**Done when:** every command above prints `ok` or the stated status.

**Verified in C-01/C-03 instead** (needs other lanes or real accounts):
- Real claude.ai and ChatGPT connectors through the web consent page (Lane 4), Path 5.
- Real FCM delivery on an Android phone in the `digest` channel, the deep link opening the digest screen, and `opened_at` logged; the Telegram digest through Lane 3's real sender (Path 6).
- `/remind 1` from Telegram fired by `send_reminder` (Path 3).
- Ask against Lane 1's real hybrid search and the Gateway Sonnet model.
