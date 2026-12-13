# L5-03a: Server connection Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Server connection (part 1 of 2 of L5-03 "Server connection and Google sign-in")

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-5-extension.md](../../plans/lane-5-extension.md) ("Global Constraints" apply to this ticket).

---

### L5-03a: Server connection

Split from L5-03 (server settings and the popup's API client). Depends on: L5-01 · Blocks: L5-03b, L5-05b, L5-06, L5-10 · Parallel with: L5-02, L5-04a · Size: 1.0 h · Features: F04

**Files**
- Create: `apps/extension/src/lib/server.ts`, `src/lib/popup-api.ts`.
- Test: `src/lib/server.test.ts`.

**Interfaces**
- Consumes: `createApiClient(baseUrl: string, getAccessToken: () => Promise<string | null>)` and `components['schemas']['ServerConfig']` from `@snipple/api-client`; `send` from L5-01.
- Produces:
```ts
// server.ts (no Supabase, no auth.ts import: the popup may import it)
export type ServerSettings = { baseUrl: string; config: components['schemas']['ServerConfig'] };
export const DEFAULT_SERVER_URL: string;                            // import.meta.env.WXT_DEFAULT_SERVER_URL || 'http://localhost:8080'
export function normalizeServerUrl(input: string): string;        // origin only; throws ServerError
export async function connectServer(input: string): Promise<ServerSettings>; // GET /v1/config, stores local:server
export async function getServer(): Promise<ServerSettings | null>;           // null when nothing is stored
export async function ensureServer(): Promise<ServerSettings>;               // getServer() ?? connectServer(DEFAULT_SERVER_URL)
export class ServerError extends Error { code: 'invalid' | 'insecure' | 'unreachable' | 'not_snipple' }
// popup-api.ts
export function popupApi(s: ServerSettings): ReturnType<typeof createApiClient>; // token via send<string | null>({ type: 'get-token' })
```

- [ ] **Step 1: proposed tests** (written only when asked, each justified in the PR) (`server.test.ts`, `fakeBrowser`, `fetch` stubbed): `normalizeServerUrl('snipple.example.com/')` → `'https://snipple.example.com'`; `'http://localhost:8080/'` → `'http://localhost:8080'`; `'https://x.example/app/'` → `'https://x.example'`; `'http://x.example'` throws `insecure` (plain http only for `localhost` and `127.0.0.1`); `'ftp://x.example'` throws `invalid`. `connectServer` with `fetch` stubbed to a ServerConfig JSON → returns `{baseUrl, config}` and `storage.getItem('local:server')` equals it; stubbed to `text/html` `<!doctype html>` (Caddy's SPA fallback on a non-snipple host) → `not_snipple`; JSON without `supabase_url` → `not_snipple`; `fetch` rejecting → `unreachable`. `getServer()` on empty storage → `null`. `ensureServer connects the default once`: empty storage → exactly one `GET http://localhost:8080/v1/config` (no env in tests) and the result is stored; a second `ensureServer()` makes no request.
- [ ] **Step 2:** `bun run --cwd apps/extension test -- server` → FAIL.
- [ ] **Step 3: Implement.** Storage key `local:server` through WXT `storage`. `popupApi` = `createApiClient(s.baseUrl, () => send<string | null>({ type: 'get-token' }))`.
- [ ] **Step 4:** `bun run --cwd apps/extension test -- server` → PASS.

**Done when:** `bun run --cwd apps/extension test -- server` passes.
