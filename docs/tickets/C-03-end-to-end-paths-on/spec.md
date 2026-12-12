---
id: C-03
title: "End-to-end paths on the deployed instance"
lane: phase-c-integrate-ship
size_h: 2.5
waits_for: [C-04a]
blocks: [C-08d, C-09]
features: []
---

# C-03: End-to-end paths on the deployed instance

## Why

Each lane built its side against fakes. This ticket proves the pieces work together for a real user on the deployed instance, before anyone is told it is live. Two people can split the paths (1–3 and 4–7); the waits in Path 2 (transcripts) and Path 6 (digest hour) overlap the others.

## What it must do

- Run each path from README "Cross-lane end-to-end paths" by hand on the deployed instance, with test keys and a fresh test account (Path 4 uses its own second fresh account).
- Write pass or fail, and what was seen, for each path to `docs/plans/e2e-day2.md`.
- Env changes on the VPS follow `deploy/README.md` "Change an env value and redeploy": edit the value in Infisical `prod`, then `kamal deploy --skip-push --version=<running sha>`. Restoring works the same way.
- Path 1, live save:
  - A public Hindi or Marathi reel, shared from a debug APK on a real phone, goes `queued → fetching → processing → ready` within 2 min.
  - Detail shows the original-language transcript, English and original-language summaries, on-screen text, tags, and up to 3 related saves.
  - A vague English phrase finds it in `hybrid` mode.
- Path 2, import:
  - A real Instagram export ("All time") is uploaded on the web, and the counts climb.
  - Items are searchable from captions before any transcript exists.
  - An opened item shows "deepening", then a transcript.
  - A live save made during the import is processed first.
- Path 3, Telegram, with the bot Infisical holds (C-01's test bot until C-07):
  - Link with the code from Settings.
  - Two links in one message → two saves; plain text → a note on the last.
  - `/find` → top 3; the "ready" reply lists related saves; `/remind 1` → a reminder in the app.
- Path 4, quota and billing, on a second fresh account with no saves this month:
  - Set `LIMIT_FREE_SAVES=3` in Infisical `prod` and redeploy. Restore `100` afterwards.
  - 5 saves → 2 `over_quota`, searchable by caption.
  - Dodo test-mode upgrade → both process.
  - Cancel in the portal → the plan goes back to free after the webhook.
- Path 5, MCP:
  - Add the connector in claude.ai (and ChatGPT developer mode) with `https://<domain>/mcp` → consent page → approve.
  - `search_saves` links open the original post.
  - If S1 was no-go: Claude Desktop with an API token instead.
- Path 6, resurfacing and sharing:
  - The debug APK carries `google-services.json` from Infisical (L4A-11 Step 5); without it no push arrives.
  - A digest set to the current hour → FCM push in the `digest` channel, plus a Telegram message.
  - A muted `digest` channel still lets a reminder through in `reminders`.
  - Opening the digest logs `digest_events.opened_at`.
  - `/c/<slug>` in a private window shows title, summary, note and link only.
- Path 7, keep and leave:
  - Export JSON and CSV.
  - Delete the account from web, and a second account from Android → the auth user and all rows are gone, and the Dodo subscription is cancelled.
  - The old token gets 401.
- PostHog checks (moved from C-04):
  - an `item_saved` event from these paths appears, with no content properties;
  - the first server error appears under Error tracking. If none happened, point `FETCHER_URL` at a closed port, save one URL, then restore it.
- After Path 4, unless C-08d has already gone live, set `BILLING_UPGRADE_ENABLED=false` in Infisical `prod` and redeploy (D34). The Dodo test keys stay, because `BILLING=on` requires them; checkout answers 409 while the flag is off. Then `GET /v1/config` shows `upgrade_enabled: false`.
- A failing path gets an owner, a merged fix and a re-run.

## Gives

- `docs/plans/e2e-day2.md` with the result of all seven paths and the PostHog checks.
- Hosted settings back at their defaults (`LIMIT_FREE_SAVES=100`, `FETCHER_URL` restored), and `BILLING_UPGRADE_ENABLED=false` unless Dodo is live.

## Uses

- The deployed instance, production settings and `deploy/README.md` from C-01 and C-04a.
- Every lane's work merged in C-02.
- The consent page from L4B-11; Lane 7's runbook for the Dodo cancel; the debug APK and `google-services.json` from Lane 4a (L4A-11).

## Out of scope

- The Telegram path on staging with a test bot: C-01. The production bot: C-07.
- Self-host install: C-05. Benchmark: C-06b. Load check, monitoring, backups: C-04b, C-04c.
- Deleting the test accounts made here: C-09.

## Done when

- `docs/plans/e2e-day2.md` shows all seven paths and both PostHog checks passing, or each failure has an owner and a fix merged and re-run.
- `curl -s https://<domain>/v1/config | jq .upgrade_enabled` prints `false`, unless C-08d is live.

## Read first

- Lane overview: [docs/plans/phase-c-integrate-ship.md](../../plans/phase-c-integrate-ship.md)
- Plan: [plan.md](plan.md)
- `docs/plans/README.md`: Order of work ("Cross-lane end-to-end paths"); Decisions taken D34
- `docs/architecture.md`: Search; Resurfacing; Push notifications; Account deletion; Billing and quotas (hosted only); Telegram bot (inside the worker); Product analytics, errors and flags (PostHog)
