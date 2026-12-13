---
id: L4B-11
title: "MCP OAuth consent page"
lane: lane-4b-web
size_h: 2.0
waits_for: [L4B-04]
blocks: [L4B-13, L4B-14]
features: [F12]
---

# L4B-11: MCP OAuth consent page

## Why

When someone connects Claude or ChatGPT to Snipple, Supabase's OAuth server sends them to our consent page. It says in plain words what the AI app can do, and shows where it will send them back, so a fake app named "Claude" can't trick them. Skip this ticket if `docs/research/s1-results.md` says OAuth is a no-go (L4B-12 runs instead).

## What it must do

- Route `/oauth/consent`, inside `(app)` (session guard) but outside `(shell)` (no app bar).
- No `authorization_id` (`authorizationId(params)` returns `null` for a missing or blank one): "This request has expired. Start the connection again from your AI app." and no call.
- Otherwise load the details and show:
  - "**<client name>** wants to search and read your saves." (name as text; empty name: "An unnamed app");
  - "It will send you back to **<redirect host>**." (`URL.host`, so a port shows; when the host is empty or the URI doesn't parse, as with `com.example.app:/cb`, the whole `redirect_uri`);
  - the scope list: `openid` "Confirm it's you", `email` "See your email address", `profile` "See your name and picture", any other scope verbatim;
  - "It can't change or delete anything." (MCP is read-only, decision 13);
  - "Signed in as <email>. Not you? Sign out" (sign out returns to `/sign-in?next=<this page>`).
- "Allow" (primary) and "Deny" (outline), both busy while deciding, then `location.assign(redirect)`. Never approve without a click.
- Assumed until S1 says otherwise: when consent was already given, the details response carries `redirect_url` (and no client). Then `consentView` sets `alreadyApproved` to it and the page redirects at once. If S1 records another field name, only `consent.ts` changes.
- Errors (expired, unknown id): the expired message.
- The supabase-js method names live only in `consent.ts`; correct them from S1's record if they differ.

## Gives

- `modules/oauth/lib/consent.ts`: `AuthorizationDetails`, `ConsentView`, `authorizationId`, `consentView`, `scopeLabels`, `decide`.
- `modules/oauth/consent-page.svelte`, route `routes/(app)/oauth/consent/+page.svelte`.
- The authorization URL `https://<domain>/app/oauth/consent` that Supabase is configured with (C-04, A-12).

## Uses

- The `(app)` session guard and `signOut` from L4B-04; `Runtime` from L4B-03.
- supabase-js `auth.oauth.getAuthorizationDetails`, `approveAuthorization`, `denyAuthorization`, names checked by the S1 spike (A-12, `docs/research/s1-results.md`).
- `Button`, `Alert` from L5-11.

## Out of scope

- The MCP endpoint and its tools: Lane 6 (L6-05, L6-06).
- The API tokens fallback: L4B-12 (only if S1 is no-go).
- The `consent_allow` and `consent_deny` taps: L4B-14.

## Done when

`bun run --cwd apps/web test -- consent && bun run --cwd apps/web check-types` passes.

## Read first

- Lane overview: [docs/plans/lane-4b-web.md](../../plans/lane-4b-web.md) (Review Focus 3)
- Plan: [plan.md](plan.md)
- [docs/architecture.md](../../architecture.md): "Auth", "API server (`server/`, mode `api`)" (MCP endpoint), "Spikes (compressed into the first hours of the build; see roadmap)"; decisions 3, 13.
- [docs/brand/journeys.md](../../brand/journeys.md) "Journeys" (J11); [docs/brand/voice.md](../../brand/voice.md) "Tone rules".
