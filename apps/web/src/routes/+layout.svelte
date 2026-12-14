<script lang="ts">
  import { afterNavigate } from "$app/navigation";
  import { page } from "$app/state";
  import { QueryClientProvider } from "@tanstack/svelte-query";
  import type { Snippet } from "svelte";
  import { pageview } from "#lib/analytics.ts";
  import { queryClient } from "#lib/query-client.ts";
  import "../styles/globals.css";

  interface LayoutProps {
    children: Snippet;
  }

  let { children }: LayoutProps = $props();

  afterNavigate(() => pageview(page.route.id));
</script>

<svelte:head>
  <title>Snipple</title>
</svelte:head>

<QueryClientProvider client={queryClient}>
  {@render children()}
</QueryClientProvider>
