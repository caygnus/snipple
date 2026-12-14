<script lang="ts">
  import type { Snippet } from "svelte";
  import { base } from "#lib/base.ts";

  let { title, children }: { title: string; children: Snippet } = $props();
</script>

<svelte:head>
  <title>{title} · Snipple</title>
</svelte:head>

<main class="mx-auto flex min-h-dvh w-full max-w-2xl flex-col gap-6 px-4 py-6">
  <header>
    <a href="{base}/" class="inline-flex min-h-12 items-center text-heading">Snipple</a>
  </header>
  <article class="flex flex-col gap-4">
    <h1 class="text-title">{title}</h1>
    {@render children()}
  </article>
  <footer class="mt-auto flex flex-wrap gap-x-4 text-caption">
    <a href="{base}/privacy" class="inline-flex min-h-11 items-center underline">Privacy policy</a>
    <a href="{base}/delete-account" class="inline-flex min-h-11 items-center underline">Delete your account</a>
  </footer>
</main>
