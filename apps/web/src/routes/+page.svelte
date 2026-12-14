<script lang="ts">
  import AppBar from "#lib/components/app-bar.svelte";
  import LandingPage from "#modules/landing/landing-page.svelte";
  import { playHref } from "#modules/landing/lib/landing.ts";
  import SearchPage from "#modules/search/search-page.svelte";

  let { data } = $props();
</script>

{#if data.view === "find"}
  <AppBar />
  <main class="mx-auto w-full max-w-3xl px-4 py-6">
    <SearchPage rt={data.rt} />
  </main>
{:else}
  <LandingPage playHref={playHref(data.rt.config.play_url)} />
{/if}
