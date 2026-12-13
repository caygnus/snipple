# @snipple/ui

Rules for changing `@snipple/ui`. The root AGENTS.md applies too.

## Using a component

1. Use it as it is, with its own props and variants.
2. If that is not enough, wrap it. `class` may change layout only: spacing,
   width, position.
3. If it still does not fit, stop and ask. Never copy or restyle it.

- Something `@snipple/ui` lacks is added here first, never in an app.
- A new variant needs a regular use across screens. A one-off look overrides
  with `class` where the component is used.
- Do not change an existing component unless you were asked to.

## Colors and style

- Colors come from the tokens in `src/styles/tokens.css`, used directly:
  `bg-surface-raised`, `text-text-primary`, `border-line`. Never a hex value or
  another palette's names.
- A one-off color gets the nearest token, not a new one.
- No opacity on a color by default. Use it only when something must show
  through, such as a scrim over content.
- Borders are 1px `border-line` on every surface.
- Spacing uses Tailwind's scale. A made-up size like `w-[372px]` needs a reason.
- Merge classes with Svelte's `class={[...]}`; no `tailwind-merge`.
- Animate only `transform` and `opacity`, for 150 ms with `ease-out`.
- Loading boxes are skeletons; `Spinner` is only for a pending button or a
  short wait under a button.

## Phone sizes

- Anything a finger taps is at least 44px tall. List and menu rows are 48px.
- Body text stays at least 14px.
- Phone sizes sit behind the selectors that exist, such as `max-md:`, so the
  desktop sizes do not change.

## Tokens

- A token is a CSS variable in `tokens.css` with a `light-dark()` pair, so a
  color needs no `dark:` class.
- A new token needs two screens that share it, and a row in
  `docs/brand/colour.md`.
