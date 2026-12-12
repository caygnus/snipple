---
id: L5-11
title: "`packages/ui` components (moved from Lane 4b as L4B-01, D49)"
lane: lane-5-extension
size_h: 1.5
waits_for: [A-GATE]
blocks: [L4B-04, L5-01, L5-06, L5-10]
features: []
---

# L5-11: `packages/ui` components (moved from Lane 4b as L4B-01, D49)

## Why

The web app and the extension popup share one small set of Svelte components, styled with the Snipple brand. Building them once, first, lets Lane 4b (web) and this lane's popup start on real components instead of stand-ins.

## What it must do

- Fill the `packages/ui` skeleton: `package.json` deps and exports as kip (`.` → `./src/index.ts` with the `svelte` condition, `./styles` → `./src/styles/index.css`), script `check-types` = `svelte-check --tsconfig ./tsconfig.json --fail-on-warnings`.
- `tokens.css` is a Tailwind `@theme` block holding the Marker tokens from `docs/brand/colour.md` (decision 53) as `--color-<token>: light-dark(<light>, <dark>)`, with the exact names there (`--color-surface-page` … `--color-danger`), so Tailwind generates `bg-<token>`, `text-<token>`, `border-<token>`, `outline-<token>` utilities; `:root { color-scheme: light dark }`. Components use only these utilities (each variant's class list is in the plan), never kip's palette (D50).
- Type tokens from `docs/brand/type.md`: `--font-sans` Hanken Grotesk with Noto Sans Devanagari as fallback, and the web size steps as `--text-*`. Both fonts are bundled from `@fontsource` packages imported in `src/styles/index.css` (the MV3 popup cannot load remote fonts, and the web app makes no Google Fonts request). No quote-card fonts (D52).
- Five components: `Button` (variants `primary`, `outline`, `ghost`, `danger`; sizes `sm`, `default`, `lg`; `busy` sets `disabled`, `aria-busy="true"` and shows `Spinner` before the kept label; renders `<a>` when `href` is set), `Input` (48 px field, `aria-invalid` when `invalid`), `Card` (a `<section>`), `Alert` (`role="alert"` for error, `role="status"` otherwise), `Spinner` (`motion-reduce:animate-none`, `aria-hidden` unless it has a `label`).
- Class merging is Svelte 5's `class={[...]}`; no `tailwind-merge`.
- README tells apps to import `@snipple/ui/styles` once after Tailwind and add an `@source` line for `packages/ui/src`. `AGENTS.md` is kip's, renamed to `@snipple/ui`, with the spinner rule: skeletons for loading boxes, `Spinner` only for a pending button or a short wait under a button.
- Post the export list to Lane 4b when done.

## Gives

- From `@snipple/ui`: `buttonVariants`, `Button`, `inputVariants`, `Input`, `cardVariants`, `Card`, `alertVariants`, `Alert`, `Spinner`, with the props listed in the plan's Interfaces block.
- `@snipple/ui/styles` (tokens and base styles).

## Uses

- The `packages/ui` skeleton (Tailwind 4 styles, CVA, bits-ui, empty `index.ts`) from A-01.

## Out of scope

- Any toast queue: a "toast" is an `Alert` shown inline where the action happened.
- A dialog wrapper over `bits-ui`: no v1 screen needs one yet.
- Components added later by Lane 4b (for example in L4B-04) once this merges; the popup screens themselves are L5-06.

## Done when

`bun run --cwd packages/ui check-types` exits 0, `grep -c "export" packages/ui/src/index.ts` ≥ 9, and `ls packages/ui/src/components/*/*.svelte | wc -l` prints `5`.

## Read first

- Lane overview: [docs/plans/lane-5-extension.md](../../plans/lane-5-extension.md)
- Plan: [plan.md](plan.md)
- Brand: [docs/brand/colour.md](../../brand/colour.md) "Tokens (Marker, the default theme)", [docs/brand/type.md](../../brand/type.md) "The system" and "Scale", [docs/brand/design-language.md](../../brand/design-language.md).
- `docs/architecture.md` "Tools and packages (final, 2026-12-13)" > "Web app (`apps/web`, as kip's `apps/web`)"; decisions 21 and 49.
- `docs/plans/README.md` D49, D50, D52.
