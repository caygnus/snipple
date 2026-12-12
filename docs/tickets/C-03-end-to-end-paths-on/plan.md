# C-03: End-to-end paths on the deployed instance Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** End-to-end paths on the deployed instance

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/phase-c-integrate-ship.md](../../plans/phase-c-integrate-ship.md) ("Global Constraints" apply to this ticket).

---

### C-03: End-to-end paths on the deployed instance

Depends on: C-04a (deployed with production settings and test keys) · Blocks: C-08d, C-09 · Size: 2.5 h (was 1.5 h; +1 h because seven paths, a real import with transcripts, a digest hour and two deletions don't fit 1.5 h). Two people can split it: one takes Paths 1–3, the other Paths 4–7 and Steps 8–9.

Each path from README "Cross-lane end-to-end paths" is run by hand on the deployed instance with a fresh test account. Results go to `docs/plans/e2e-day2.md`: pass or fail, and what was seen. Every env change below follows `deploy/README.md` "Change an env value and redeploy": edit the value in Infisical `prod`, then `kamal deploy --skip-push --version=<the sha kamal app version prints>`. Restore the same way.

**Files:** Create: `docs/plans/e2e-day2.md`.

- [ ] **Path 1, live save:** build the debug APK locally (`google-services.json` from Infisical in `apps/android/app/`, as in L4A-11 Step 5) and install it on a real phone; server URL `https://snipple.caygnus.com`.
  - Share a public Hindi or Marathi reel → the item goes `queued → fetching → processing → ready` within 2 min.
  - Detail shows the transcript in the original language, an English summary plus an original-language summary, on-screen text, tags, and up to 3 related saves.
  - Search by a vague English phrase finds it in `hybrid` mode.
- [ ] **Path 2, import:** upload a real Instagram export (a team member's own, "All time") through the web app.
  - Progress counts climb.
  - Items become searchable from captions before any transcript exists.
  - Opening one shows "deepening", and then a transcript.
  - A live save made during the import is processed first.
- [ ] **Path 3, Telegram** (with the bot whose token is in Infisical `prod`: C-01's test bot until C-07 switches it):
  - Link with the code from Settings.
  - Forward two links in one message → two saves; plain text → a note on the last.
  - `/find` → top 3; the "ready" reply lists related saves; `/remind 1` → the reminder appears in the app.
- [ ] **Path 4, quota and billing.** Use a **second fresh account** with no saves this month; Paths 1–3's account already has saves.
  1. Set `LIMIT_FREE_SAVES=3` in Infisical `prod` and redeploy. Staging and production are the same VPS and domain.
  2. Save 5 items → 2 are `over_quota` and searchable by caption.
  3. Upgrade through Dodo's test-mode checkout with a test card → both process.
  4. Cancel in Dodo's customer portal → the plan goes back to free after the webhook (Lane 7's runbook).
  5. Set `LIMIT_FREE_SAVES=100` and redeploy. `GET /v1/me` on a fresh account shows `usage.limits.saves: 100`.
- [ ] **Path 5, MCP:** add the connector in claude.ai (and ChatGPT developer mode) with `https://snipple.caygnus.com/mcp` → consent page in the web app → approve → ask "find my save about <topic>" → the `search_saves` result links open the original post. If S1 was no-go: Claude Desktop with an API token instead (Lane 6 fallback).
- [ ] **Path 6, resurfacing and sharing** (the Path 1 phone, with Telegram linked):
  - Set the digest to the current local hour → within the hour an FCM push arrives in the `digest` channel, and a Telegram message arrives.
  - With the `digest` channel muted in Android settings, a reminder still comes through in `reminders`.
  - Opening the digest logs `digest_events.opened_at`: `psql "$MIGRATE_DATABASE_URL" -tAc "select opened_at from app.digest_events order by sent_at desc limit 1"` is not null.
  - Publish a folder → `/c/<slug>` in a private window shows title, summary, note and link only.
- [ ] **Path 7, keep and leave:**
  - Export JSON and CSV.
  - Delete the account from the web, and a second account (the Path 4 one) from the Android app → the Supabase auth user and all rows are gone, and the Dodo subscription is cancelled.
  - The same token now gets 401.
- [ ] **Step 8: PostHog** (moved from C-04 so it no longer waits on this ticket's traffic):
  - In the EU project, an `item_saved` event from these paths appears, with no content properties (no URL, caption, title or note).
  - The first server error appears under Error tracking. If none happened, set `FETCHER_URL=http://127.0.0.1:9` and redeploy, save one URL, check the error appears, then restore `FETCHER_URL` and redeploy.
  Record both in `e2e-day2.md`.
- [ ] **Step 9: Billing back to free-only** (D34). Unless C-08d has already gone live, set `BILLING_UPGRADE_ENABLED=false` in Infisical `prod` and redeploy. The Dodo `test_mode` keys stay: `BILLING=on` requires them (A-02), and checkout answers 409 `upgrade_unavailable` while the flag is off. `curl -s https://snipple.caygnus.com/v1/config | jq .upgrade_enabled` → `false`.

**Done when:**
- `docs/plans/e2e-day2.md` shows all seven paths and Step 8 passing, or each failure has an owner and a fix merged and re-run.
- Step 9's curl prints `false`, unless C-08d is live.
