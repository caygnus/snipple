# L4B-11: MCP OAuth consent page Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** MCP OAuth consent page

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-4b-web.md](../../plans/lane-4b-web.md) ("Global Constraints" apply to this ticket).

---

### L4B-11: MCP OAuth consent page

Depends on: L4B-04 · Blocks: L4B-13, L4B-14 · Parallel with: L4B-09, L4B-10 · Size: 2 h · Features: F12

Skip if `docs/research/s1-results.md` says **OAuth: no-go** (then L4B-12 runs instead).

**Files**
- Create: `apps/web/src/modules/oauth/consent-page.svelte`, `apps/web/src/modules/oauth/lib/consent.ts`, `apps/web/src/modules/oauth/lib/consent.test.ts`, `apps/web/src/routes/(app)/oauth/consent/+page.svelte` (inside `(app)` for the session guard, outside `(shell)`: no app bar, as kip's `(app)/onboarding`).

**Interfaces** (the supabase-js 2.120 names as known at planning; **flag:** S1 records the exact method names and response fields, and only `consent.ts` changes if they differ)
```ts
// supabase.auth.oauth.getAuthorizationDetails(authorizationId) → { data: AuthorizationDetails, error }
// supabase.auth.oauth.approveAuthorization(authorizationId)    → { data: { redirect_to }, error }
// supabase.auth.oauth.denyAuthorization(authorizationId)       → { data: { redirect_to }, error }
// (approve/deny may answer redirect_url rather than redirect_to; S1 decides, and only decide() changes)
export type AuthorizationDetails = { client?: { name?: string; uri?: string; logo_uri?: string }; redirect_uri?: string; scope?: string; user?: { email?: string }; redirect_url?: string }; // redirect_url: ASSUMED field when consent was already given (S1 confirms)
export type ConsentView = { clientName: string; redirectHost: string; scopes: string[]; alreadyApproved?: string };
export function authorizationId(params: URLSearchParams): string | null; // params.get("authorization_id")?.trim() || null; the page makes no call when null
export function consentView(d: AuthorizationDetails): ConsentView; // alreadyApproved = d.redirect_url; redirectHost = new URL(redirect_uri).host, or the whole redirect_uri when that host is "" or the URL doesn't parse
export function scopeLabels(scope: string): string[]; // split on spaces
export function decide(rt: Runtime, id: string, approve: boolean): Promise<string>; // returns the redirect URL; throws ApiError-like on error
```
- `scopeLabels`: `openid` → "Confirm it's you", `email` → "See your email address", `profile` → "See your name and picture"; any other scope shown verbatim as text.
- Page: `authorizationId(page.url.searchParams)` is `null` → "This request has expired. Start the connection again from your AI app." and no call. Else load details: "**<client name>** wants to search and read your saves." (client name as text), "It will send you back to **<redirect host>**.", the scope list, the fixed line "It can't change or delete anything." (MCP is read-only, decision 13), "Signed in as <email>. Not you? Sign out" (sign out returns to `/sign-in?next=<this page>`). Buttons "Allow" (primary) and "Deny" (outline), both `busy` while deciding, then `location.assign(redirect)`. When `consentView(...).alreadyApproved` is set (the assumed `redirect_url` field), the page calls `location.assign(alreadyApproved)` at once and renders no buttons. Errors (expired, unknown id) → the expired message.
- Supabase settings (C-04 Step 3, A-12): authorization URL `https://<domain>/app/oauth/consent`.

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR) (`consent.test.ts`): `consentView({ client: { name: "Claude" }, redirect_uri: "https://evil.example/cb", scope: "openid email" })` → `{ clientName: "Claude", redirectHost: "evil.example", scopes: ["Confirm it's you", "See your email address"] }`; `scopeLabels("openid mcp:read")` → `["Confirm it's you", "mcp:read"]`; `consentView` with an empty name → `clientName: "An unnamed app"`; `redirect_uri` `http://localhost:3000/cb` → `redirectHost` `"localhost:3000"`; `redirect_uri` `com.example.app:/oauth` → `redirectHost` `"com.example.app:/oauth"`; `consentView({ redirect_url: "https://claude.ai/cb?code=x" })` → `alreadyApproved` `"https://claude.ai/cb?code=x"`; `authorizationId(new URLSearchParams(""))` and `("authorization_id=%20")` → `null`, `("authorization_id=abc")` → `"abc"`; `decide` with a fake `supabase.auth.oauth` calls `approveAuthorization("abc")` for `true`, `denyAuthorization("abc")` for `false`, and returns `redirect_to`.
- [ ] Step 2: FAIL. Step 3: Implement. Step 4: PASS.

**Done when:** `bun run --cwd apps/web test -- consent && bun run --cwd apps/web check-types` passes.
