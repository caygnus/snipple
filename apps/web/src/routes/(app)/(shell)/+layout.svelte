<script lang="ts">
  import type { Snippet } from "svelte";
  import AppBar from "#lib/components/app-bar.svelte";

  let { children }: { children: Snippet } = $props();
</script>

<AppBar />
<main class="mx-auto w-full max-w-3xl px-4 py-6">
  {@render children()}
</main>
