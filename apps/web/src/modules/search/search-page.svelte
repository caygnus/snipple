<script lang="ts">
  import { goto } from "$app/navigation";
  import { page } from "$app/state";
  import {
    createInfiniteQuery,
    createQuery,
  } from "@tanstack/svelte-query";
  import { Alert, Button, inputVariants, Spinner } from "@snipple/ui";
  import { tap } from "#lib/analytics.ts";
  import { errorMessage, unwrap } from "#lib/api-error.ts";
  import { platformsQuery } from "#lib/platforms.ts";
  import type { Runtime } from "#lib/runtime.ts";
  import Filters from "./components/filters.svelte";
  import ItemRow from "./components/item-row.svelte";
  import {
    PAGE_SIZE,
    emptyKind,
    parseSearch,
    searchHref,
    toFilterQuery,
    type SearchState,
  } from "./lib/params.ts";

  let { rt }: { rt: Runtime } = $props();

  const current = $derived(parseSearch(page.url.searchParams));
  const filters = $derived(toFilterQuery(current));

  const platforms = createQuery(() => platformsQuery(rt));

  const found = createQuery(() => ({
    queryKey: ["search", current],
    enabled: current.q !== "",
    queryFn: () =>
      unwrap(
        rt.api.GET("/v1/search", {
          params: {
            query: { q: current.q, mode: current.mode, limit: PAGE_SIZE, ...filters },
          },
        }),
      ),
  }));

  const listed = createInfiniteQuery(() => ({
    queryKey: ["items", { ...current, q: "" }],
    enabled: current.q === "",
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam }) =>
      unwrap(
        rt.api.GET("/v1/items", {
          params: {
            query: { cursor: pageParam, limit: PAGE_SIZE, ...filters },
          },
        }),
      ),
    getNextPageParam: (p) => p.next_cursor,
  }));

  const searching = $derived(current.q !== "");
  const active = $derived(searching ? found : listed);
  const items = $derived(
    searching
      ? (found.data?.results ?? []).map((r) => r.item)
      : (listed.data?.pages.flatMap((p) => p.items ?? []) ?? []),
  );

  let draft = $state("");
  $effect(() => {
    draft = current.q;
  });

  const go = (next: SearchState) => {
    tap("filter_change");
    return goto(searchHref(next), { reset: false });
  };
</script>

<svelte:head>
  <title>Find · Snipple</title>
</svelte:head>

<div class="flex flex-col gap-6">
  <h1 class="text-title">What do you remember?</h1>

  <form
    role="search"
    class="flex gap-2"
    onsubmit={(e) => {
      e.preventDefault();
      tap("search_submit");
      goto(searchHref({ ...current, q: draft.trim() }));
    }}
  >
    <input
      type="search"
      name="q"
      maxlength={500}
      placeholder="Type what you remember"
      aria-label="Search your saves"
      class={[inputVariants(), "min-w-0 flex-1"]}
      bind:value={draft}
    />
    <Button type="submit">Search</Button>
  </form>

  <Filters state={current} platforms={platforms.data ?? []} onchange={go} />

  {#if searching && found.data?.fell_back_to_keyword}
    <Alert tone="info">
      Matched on words only: meaning search is unavailable right now.
    </Alert>
  {/if}

  {#if active.isError}
    <Alert tone="error">{errorMessage(active.error)}</Alert>
  {:else if active.isPending}
    <Spinner />
  {:else if items.length === 0}
    <div class="flex flex-col items-start gap-2">
      {#if emptyKind(current) === "no_saves"}
        <h2 class="text-heading">Nothing here yet</h2>
        <p class="text-text-secondary">
          Share a reel to Snipple, or bring in the saves you already have.
        </p>
        <Button href="/import">Bring in my saves</Button>
      {:else}
        <h2 class="text-heading">Nothing matches that yet</h2>
        <p class="text-text-secondary">
          Try another detail: a place, a dish, something someone said.
        </p>
      {/if}
    </div>
  {:else}
    <ul class="flex flex-col gap-3">
      {#each items as item (item.id)}
        <li><ItemRow {item} /></li>
      {/each}
    </ul>
    {#if !searching && listed.hasNextPage}
      <Button
        variant="outline"
        busy={listed.isFetchingNextPage}
        onclick={() => listed.fetchNextPage()}
      >
        Show more
      </Button>
    {/if}
  {/if}
</div>
