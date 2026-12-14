<script lang="ts">
  import { onMount } from "svelte";
  import { Alert, Button, Spinner, buttonVariants, inputVariants } from "@snipple/ui";
  import {
    createMutation,
    createQuery,
    useQueryClient,
  } from "@tanstack/svelte-query";
  import PlatformBadge from "#lib/components/platform-badge.svelte";
  import { tap } from "#lib/analytics.ts";
  import { ApiError, errorMessage } from "#lib/api-error.ts";
  import { formatDate } from "#lib/format.ts";
  import { authorLabel } from "#lib/platforms.ts";
  import type { Runtime } from "#lib/runtime.ts";
  import { safeHref } from "#lib/safe-href.ts";
  import { statusLine } from "#modules/search/lib/status.ts";
  import {
    getItem,
    itemRefetchInterval,
    linkCardView,
    openItem,
    quoteViews,
    saveNote,
    sourceMeta,
  } from "./lib/item.ts";

  let { rt, id }: { rt: Runtime; id: string } = $props();

  const client = useQueryClient();

  const item = createQuery(() => ({
    queryKey: ["item", id],
    queryFn: () => getItem(rt, id),
    refetchInterval: (query) => itemRefetchInterval(query.state.data),
    retry: (count, e) => !(e instanceof ApiError && e.status === 404) && count < 1,
  }));

  const open = createMutation(() => ({ mutationFn: () => openItem(rt, id) }));
  onMount(() => open.mutate());

  let draft = $state<string | undefined>();
  const note = $derived(draft ?? item.data?.note ?? "");

  const save = createMutation(() => ({
    mutationFn: (value: string) => saveNote(rt, id, value),
    onSuccess: (card) => {
      client.setQueryData(["item", id], (old: typeof item.data) => old && { ...old, ...card });
      draft = undefined;
    },
  }));

  const data = $derived(item.data);
  const title = $derived(
    data && (data.title ?? URL.parse(data.url)?.host ?? data.url),
  );
  const meta = $derived(data && sourceMeta(data));
  const author = $derived(data && authorLabel(data.author));
  const authorHref = $derived(safeHref(data?.author?.url));
  const original = $derived(safeHref(data?.url));
  const status = $derived(data && statusLine(data.status));
  const card = $derived(data && linkCardView(data));
  const quotes = $derived(data ? quoteViews(data) : []);
</script>

<svelte:head>
  <title>{title ?? "Item"} · Snipple</title>
</svelte:head>

{#if item.isPending}
  <Spinner />
{:else if item.error instanceof ApiError && item.error.status === 404}
  <Alert tone="error">This save doesn't exist or was deleted.</Alert>
{:else if item.error}
  <Alert tone="error">{errorMessage(item.error)}</Alert>
{:else if data}
  <article class="flex flex-col gap-6">
    {#if open.data?.deepening}
      <Alert tone="info">
        Getting the transcript and on-screen text. This can take a minute.
      </Alert>
    {/if}

    <header class="flex flex-col gap-2">
      <h1 class="text-title break-words">{title}</h1>
      <p
        class="flex flex-wrap items-center gap-x-3 gap-y-1 text-caption text-text-secondary"
      >
        <PlatformBadge slug={data.platform} />
        {#if meta}<span>{meta}</span>{/if}
        {#if data.sensitive}<span class="text-label">Sensitive</span>{/if}
        {#if author}
          {#if authorHref}
            <a href={authorHref} target="_blank" rel="noopener noreferrer" class="underline">{author}</a>
          {:else}
            <span>{author}</span>
          {/if}
        {/if}
        <time datetime={data.saved_at}>{formatDate(data.saved_at)}</time>
      </p>
      {#if status}
        <p class="text-caption text-accent-text">{status}</p>
      {/if}
    </header>

    {#if original}
      <div>
        <a
          href={original}
          target="_blank"
          rel="noopener noreferrer"
          onclick={() => tap("open_original")}
          class={buttonVariants()}
        >
          Open original
        </a>
      </div>
    {/if}

    {#if data.summary}
      <p>{data.summary}</p>
    {/if}

    {#if card}
      {#if card.href}
        <a
          href={card.href}
          target="_blank"
          rel="noopener noreferrer"
          class="flex flex-col gap-1 rounded-xl border border-line bg-surface-raised p-3 hover:bg-line/40"
        >
          {#if card.title}<span class="text-heading">{card.title}</span>{/if}
          {#if card.description}
            <span class="text-text-secondary">{card.description}</span>
          {/if}
          <span class="break-all text-caption text-text-secondary">{card.href}</span>
        </a>
      {:else}
        <div class="flex flex-col gap-1 rounded-xl border border-line bg-surface-raised p-3">
          {#if card.title}<span class="text-heading">{card.title}</span>{/if}
          {#if card.description}
            <span class="text-text-secondary">{card.description}</span>
          {/if}
        </div>
      {/if}
    {/if}

    {#each quotes as q (q.label)}
      <blockquote class="ml-4 flex flex-col gap-1 border-l-2 border-line pl-3">
        <p class="text-caption text-text-secondary">
          {q.label}{#if q.handle}&nbsp;@{q.handle}{/if}
        </p>
        {#if q.text}<p>{q.text}</p>{/if}
        {#if q.href}
          <a
            href={q.href}
            target="_blank"
            rel="noopener noreferrer"
            class="inline-flex min-h-11 items-center text-label underline"
          >
            Open original
          </a>
        {/if}
      </blockquote>
    {/each}

    <form
      class="flex flex-col gap-3"
      onsubmit={(e) => {
        e.preventDefault();
        tap("note_save");
        save.mutate(note);
      }}
    >
      <label class="text-label" for="note">Your note</label>
      <textarea
        id="note"
        maxlength="5000"
        rows="5"
        class={[inputVariants(), "h-auto py-3"]}
        value={note}
        oninput={(e) => (draft = e.currentTarget.value)}
      ></textarea>
      {#if save.error}
        <Alert tone="error">{errorMessage(save.error)}</Alert>
      {/if}
      <div>
        <Button type="submit" busy={save.isPending}>Save</Button>
      </div>
    </form>
  </article>
{/if}
