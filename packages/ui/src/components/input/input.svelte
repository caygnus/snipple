<script lang="ts">
  import type { HTMLInputAttributes } from "svelte/elements";
  import { inputVariants } from "./input-variants";

  type Props = HTMLInputAttributes & { invalid?: boolean; class?: string };

  let {
    value = $bindable(),
    invalid = false,
    class: className,
    ...rest
  }: Props = $props();
</script>

<input
  class={[inputVariants(), className]}
  aria-invalid={invalid ? "true" : undefined}
  bind:value
  {...rest}
/>
