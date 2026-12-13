<script lang="ts">
  import type { components } from "@snipple/api-client";
  import PlatformBadge from "#lib/components/platform-badge.svelte";
  import { formatDate } from "#lib/format.ts";
  import { authorLabel } from "#lib/platforms.ts";
  import { safeHref } from "#lib/safe-href.ts";
  import { statusLine } from "../lib/status.ts";
  import { thumbView } from "../lib/thumb.ts";

  let { item }: { item: components["schemas"]["ItemCard"] } = $props();

  let revealed = $state(false);
  let broken = $state(false);

  const thumb = $derived(thumbView(item, revealed));
  const title = $derived(item.title ?? URL.parse(item.url)?.host ?? item.url);
  const author = $derived(authorLabel(item.author));
  const authorHref = $derived(safeHref(item.author?.url));
  const original = $derived(safeHref(item.url));
  const status = $derived(statusLine(item.status));
</script>

<article
  class="relative flex gap-3 rounded-xl border border-line bg-surface-raised p-3 hover:bg-line/40"
>
  <div
    class="relative z-10 size-20 shrink-0 overflow-hidden rounded-lg border border-line bg-surface-page"
  >
    {#if thumb.src && !broken}
      <img
        src={thumb.src}
        alt=""
        referrerpolicy="no-referrer"
        loading="lazy"
        class="size-full object-cover"
        style:filter={thumb.blurred ? "blur(16px)" : undefined}
        onerror={() => (broken = true)}
      />
      {#if thumb.sensitiveLabel}
        <button
          type="button"
          class="absolute inset-0 flex items-center justify-center bg-surface-page/40 text-label"
          onclick={() => (revealed = true)}
        >
          Sensitive
        </button>
      {/if}
    {:else}
      <div class="flex size-full items-center justify-center p-1">
        <PlatformBadge slug={item.platform} />
      </div>
    {/if}
  </div>

  <div class="flex min-w-0 flex-1 flex-col gap-1">
    <h3 class="text-heading">
      <a
        href={`/items/${encodeURIComponent(item.id)}`}
        class="line-clamp-2 after:absolute after:inset-0 after:content-['']"
      >
        {title}
      </a>
    </h3>

    <p
      class="flex flex-wrap items-center gap-x-3 gap-y-1 text-caption text-text-secondary"
    >
      <PlatformBadge slug={item.platform} />
      {#if author}
        {#if authorHref}
          <a href={authorHref} class="relative z-10 underline">{author}</a>
        {:else}
          <span>{author}</span>
        {/if}
      {/if}
      <time datetime={item.saved_at}>{formatDate(item.saved_at)}</time>
    </p>

    {#if item.summary}
      <p class="line-clamp-2">{item.summary}</p>
    {/if}

    {#if status}
      <p class="text-caption text-accent-text">{status}</p>
    {/if}

    <div class="flex flex-wrap items-center gap-2">
      {#each item.tags ?? [] as tag (tag)}
        <span
          class="rounded-full border border-line px-2 text-caption text-text-secondary"
        >
          {tag}
        </span>
      {/each}
      {#if original}
        <a
          href={original}
          target="_blank"
          rel="noopener noreferrer"
          class="relative z-10 ml-auto inline-flex min-h-11 items-center text-label underline"
        >
          Open original
        </a>
      {/if}
    </div>
  </div>
</article>
