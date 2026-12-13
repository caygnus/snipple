<script lang="ts">
  import type { VariantProps } from "class-variance-authority";
  import type { Snippet } from "svelte";
  import type { HTMLButtonAttributes } from "svelte/elements";
  import Spinner from "../spinner/spinner.svelte";
  import { buttonVariants } from "./button-variants";

  type Props = VariantProps<typeof buttonVariants> &
    HTMLButtonAttributes & {
      busy?: boolean;
      href?: string;
      class?: string;
      children: Snippet;
    };

  let {
    variant,
    size,
    busy = false,
    href,
    disabled = false,
    class: className,
    children,
    ...rest
  }: Props = $props();
</script>

{#if href}
  <a {href} class={[buttonVariants({ variant, size }), className]}>
    {@render children()}
  </a>
{:else}
  <button
    class={[buttonVariants({ variant, size }), className]}
    disabled={busy || disabled}
    aria-busy={busy ? "true" : undefined}
    {...rest}
  >
    {#if busy}<Spinner />{/if}
    {@render children()}
  </button>
{/if}
