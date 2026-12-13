# @snipple/ui

Svelte components and Tailwind 4 styles shared by the web app and the browser
extension popup, in the Snipple brand (`docs/brand/`).

- `src/styles/`: `tokens.css` holds the Marker colour tokens (`light-dark()`
  pairs, so no `dark:` classes) and the type scale; `base.css` styles the page;
  `index.css` bundles Hanken Grotesk and Noto Sans Devanagari from
  `@fontsource` (the popup cannot load remote fonts) and imports the rest.
  `data-theme="light"` or `"dark"` on `<html>` forces a scheme; no attribute
  follows the system.
- `src/components/`: `Button`, `Input`, `Card`, `Alert`, `Spinner`, plus
  `buttonVariants`, `inputVariants`, `cardVariants` and `alertVariants` for
  elements the components do not render (a `<select>`, a `<textarea>`).

## Use it

```svelte
<script lang="ts">
  import { Alert, Button, Card, Input } from "@snipple/ui";

  let query = $state("");
</script>

<Card>
  <Input bind:value={query} placeholder="What do you remember?" />
  <Button busy={searching} onclick={search}>Search</Button>
  <Alert tone="error">Search failed. Try again.</Alert>
</Card>
```

Apps import `@snipple/ui/styles` once, after Tailwind, and add the package to
Tailwind's sources so it sees the class names:

```css
@import "tailwindcss";
@import "@snipple/ui/styles";
@source "<path to>/packages/ui/src";
```
