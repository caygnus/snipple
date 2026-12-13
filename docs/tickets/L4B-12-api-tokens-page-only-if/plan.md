# L4B-12: API tokens page (only if S1 is no-go) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** API tokens page (only if S1 is no-go)

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-4b-web.md](../../plans/lane-4b-web.md) ("Global Constraints" apply to this ticket).

---

### L4B-12: API tokens page (only if S1 is no-go)

Depends on: L4B-04, Lane 6's fallback contract change (`listTokens`, `createToken`, `revokeToken` in `@snipple/api-client`) · Blocks: L4B-13 · Parallel with: L4B-09, L4B-10 · Size: 1 h · Features: F12

**Files**
- Create: `apps/web/src/modules/tokens/tokens-page.svelte`, `apps/web/src/modules/tokens/lib/tokens.ts`, `apps/web/src/modules/tokens/lib/tokens.test.ts`, `apps/web/src/routes/(app)/(shell)/tokens/+page.svelte`; add "AI apps" to `app-bar.svelte`.

**Interfaces**
```ts
export function mcpConfigSnippet(mcpUrl: string, token: string): string; // JSON.stringify(…, null, 2) of Claude Code's .mcp.json shape: {"mcpServers":{"snipple":{"type":"http","url":mcpUrl,"headers":{"Authorization":"Bearer "+token}}}} (not Claude Desktop, which takes command/args only)
```
- List tokens (name, created), "Revoke" with an inline confirm (decision 50): "Revoke <name>? Apps using it stop working.", `Button variant="danger"` "Revoke" and `Button variant="outline"` "Cancel"; confirm → `revokeToken`, then invalidate the token list; "New token" (name 1..100) shows the token once with a copy button and `mcpConfigSnippet(config.mcp_url, token)` under the label "For Claude Code (`.mcp.json`) and other apps that take a URL and headers", then "You won't see this token again."

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR): `JSON.parse(mcpConfigSnippet("https://a.example/mcp", "t1")).mcpServers.snipple` deep-equals `{ type: "http", url: "https://a.example/mcp", headers: { Authorization: "Bearer t1" } }`.
- [ ] Step 2: FAIL. Step 3: Implement. Step 4: PASS.

**Done when:** `bun run --cwd apps/web test -- tokens && bun run --cwd apps/web check-types` passes.
