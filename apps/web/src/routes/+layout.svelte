<script lang="ts">
  import { QueryClientProvider } from "@tanstack/svelte-query";
  import type { Snippet } from "svelte";
  import { queryClient } from "#lib/query-client.ts";
  import "../styles/globals.css";

  interface LayoutProps {
    children: Snippet;
  }

  let { children }: LayoutProps = $props();
</script>

<svelte:head>
  <title>Snipple</title>
</svelte:head>

<QueryClientProvider client={queryClient}>
  {@render children()}
</QueryClientProvider>
