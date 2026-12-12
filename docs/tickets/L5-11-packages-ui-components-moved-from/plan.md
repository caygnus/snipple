# L5-11: `packages/ui` components (moved from Lane 4b as L4B-01, D49) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** `packages/ui` components (moved from Lane 4b as L4B-01, D49)

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-5-extension.md](../../plans/lane-5-extension.md) ("Global Constraints" apply to this ticket).

---

### L5-11: `packages/ui` components (moved from Lane 4b as L4B-01, D49)

Depends on: A-GATE · Blocks: L4B-04, L5-01, L5-06, L5-10 · Parallel with: L5-02 · Size: 1.5 h · Features: none (shared UI; the web app and this extension both import it)

**Files**
- Modify: `packages/ui/package.json` (deps `bits-ui` 2.24.1, `class-variance-authority`, `@fontsource-variable/hanken-grotesk`, `@fontsource/noto-sans-devanagari` (both pinned to the exact version installed, no `^`); peer deps `svelte` 5.60.2, `@lucide/svelte` 1.91.0; devDeps `svelte-check` 4.8.0, `typescript`; script `check-types` = `svelte-check --tsconfig ./tsconfig.json --fail-on-warnings`; exports `.` → `./src/index.ts` with the `svelte` condition, `./styles` → `./src/styles/index.css`, as kip), `packages/ui/src/index.ts`, `packages/ui/src/styles/tokens.css` (one Tailwind `@theme { … }` block; `:root { color-scheme: light dark; }`; the Marker tokens from `docs/brand/colour.md` "Tokens (Marker, the default theme)" (decision 53) as `--color-<token>: light-dark(<light hex>, <dark hex>)`, named as there: `--color-surface-page`, `--color-surface-raised`, `--color-text-primary`, `--color-text-secondary`, `--color-line`, `--color-action-primary-bg`, `--color-action-primary-text`, `--color-mark`, `--color-highlight-bg`, `--color-highlight-text`, `--color-accent-text`, `--color-focus-ring`, `--color-danger`; components use only these, never kip's palette names; D50; plus the type from `docs/brand/type.md`: `--font-sans: 'Hanken Grotesk Variable', 'Noto Sans Devanagari', system-ui, sans-serif` (fonts bundled: `src/styles/index.css` starts with `@import '@fontsource-variable/hanken-grotesk';`, `@import '@fontsource/noto-sans-devanagari/400.css';`, `@import '@fontsource/noto-sans-devanagari/600.css';`, because the MV3 popup's CSP blocks remote fonts), and the size steps as `--text-*` from that file's web column; no quote-card fonts, since neither the web app nor the popup draws the quote card; D52), `packages/ui/README.md`, `packages/ui/AGENTS.md` (kip's, `@repo/ui` → `@snipple/ui`; the spinner line becomes "Loading boxes are skeletons; `Spinner` is only for a pending button or a short wait under a button").
- Create: `src/components/button/button-variants.ts`, `src/components/button/button.svelte`, `src/components/input/input-variants.ts`, `src/components/input/input.svelte`, `src/components/card/card-variants.ts`, `src/components/card/card.svelte`, `src/components/alert/alert-variants.ts`, `src/components/alert/alert.svelte`, `src/components/spinner/spinner.svelte`.

**Interfaces** (Produces; the popup and the web app import exactly these)
```ts
export { buttonVariants } // variant: "primary" | "outline" | "ghost" | "danger"; size: "sm" | "default" | "lg"
export { default as Button } // props: { variant?, size?, busy?: boolean, href?: string, class?: string, children: Snippet } & HTMLButtonAttributes; renders <a> when href is set
export { inputVariants }   // kip's 48 px field; also used on <select> and <textarea>
export { default as Input } // props: { value?: string ($bindable), invalid?: boolean, class?: string } & HTMLInputAttributes; aria-invalid when invalid
export { cardVariants }    // padding: "sm" | "default"; border border-line rounded-xl bg-surface-raised
export { default as Card } // props: { padding?, class?: string, children: Snippet }; a <section>
export { alertVariants }   // tone: "info" | "success" | "error"
export { default as Alert } // props: { tone, children }; role="alert" for error, role="status" otherwise
export { default as Spinner } // props: { class?: string, label?: string }; LoaderCircle + animate-spin motion-reduce:animate-none; aria-hidden unless label
```
- "Toast" is `Alert` shown inline where the action happened; the popup uses `Alert` for its toasts (kip has no toast component; neither popup nor web needs a toast queue).
- Kip files to follow: `packages/ui/AGENTS.md`, `README.md`, `src/styles/{tokens,base,index}.css`, `src/components/{button,input}/*-variants.ts` (same paths in `kip/packages/ui`); `Spinner` from kip's inline `LoaderCircle` in `modules/chat/chat-page.svelte`.
- `bits-ui` stays a dependency for the first dialog a screen needs; no v1 web screen needs one (deletion confirms by typing `DELETE`), so no wrapper is written now.

- [ ] Step 1: Write the export lines in `src/index.ts` first and run `bun run --cwd packages/ui check-types` → FAIL (the component files don't exist yet).
- Variant classes (token utilities only; kip's structure, these colours):
  - Button base: `inline-flex items-center justify-center gap-2 rounded-lg font-semibold focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-focus-ring disabled:pointer-events-none disabled:opacity-50`; `primary` = `bg-action-primary-bg text-action-primary-text hover:opacity-90`; `outline` = `border border-line bg-surface-raised text-text-primary hover:bg-surface-page`; `ghost` = `text-text-primary hover:bg-line`; `danger` = `bg-danger text-surface-page hover:opacity-90` (always with a word, decision 50's rule); sizes `sm` = `h-9 px-3 text-sm`, `default` = `h-11 px-4`, `lg` = `h-12 px-6`.
  - Input (also `<select>`, `<textarea>`): `h-12 w-full rounded-lg border border-line bg-surface-raised px-3 text-text-primary placeholder:text-text-secondary focus-visible:outline-2 focus-visible:outline-focus-ring aria-[invalid=true]:border-danger` (`<textarea>` callers add `h-auto min-h-24 py-2`).
  - Alert: base `rounded-lg border p-3 text-sm`; `info` = `border-line bg-surface-raised text-text-primary`; `success` = `border-line bg-highlight-bg text-highlight-text`; `error` = `border-danger bg-surface-raised text-danger` (the message always says what failed; colour is never the only signal).
- [ ] Step 2: Write the variants (kip's `buttonVariants`/`inputVariants` structure with the classes above), `button.svelte` (busy → `disabled`, `aria-busy="true"`, `Spinner` before the label, label kept), `input.svelte`, `card.svelte`, `alert.svelte`, `spinner.svelte`. Class merging is Svelte 5's `class={[...]}`; no `tailwind-merge`.
- [ ] Step 3: README: usage snippet; "Apps import `@snipple/ui/styles` once after Tailwind and add `@source \"<path to>/packages/ui/src\"`" (kip `globals.css`).
- [ ] Step 4: `check-types` → PASS. Post the export list to Lane 4b.

**Done when:** `bun run --cwd packages/ui check-types` exits 0, `grep -c "export" packages/ui/src/index.ts` ≥ 9, and `ls packages/ui/src/components/*/*.svelte | wc -l` prints `5`.
