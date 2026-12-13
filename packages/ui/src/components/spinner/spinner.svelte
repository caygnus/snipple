<script lang="ts">
  import LoaderCircle from "@lucide/svelte/icons/loader-circle";

  let { class: className, label }: { class?: string; label?: string } =
    $props();
</script>

<LoaderCircle
  class={["animate-spin motion-reduce:animate-none", className]}
  aria-hidden={label ? undefined : "true"}
  aria-label={label}
  role={label ? "img" : undefined}
/>
