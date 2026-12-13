<script lang="ts">
  import type { VariantProps } from "class-variance-authority";
  import type { Snippet } from "svelte";
  import { cardVariants } from "./card-variants";

  let {
    padding,
    class: className,
    children,
  }: VariantProps<typeof cardVariants> & {
    class?: string;
    children: Snippet;
  } = $props();
</script>

<section class={[cardVariants({ padding }), className]}>
  {@render children()}
</section>
