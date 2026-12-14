<script lang="ts">
  import { Alert, Button, Card, Spinner } from "@snipple/ui";
  import type { Schemas } from "@snipple/api-client";
  import { openExternal } from "../lib/links";
  import type { SaveErrorCode, SaveState } from "../lib/messages";
  import { pollItem, type ItemDetail } from "../lib/poll";
  import { platformLabel, type PlatformInfo } from "../lib/platforms";
  import { popupApi } from "../lib/popup-api";
  import type { ServerSettings } from "../lib/server";
  import { duplicateLine, statusLine } from "../lib/status";

  let {
    save,
    server,
    platforms,
  }: {
    save: SaveState;
    server: ServerSettings;
    platforms: PlatformInfo[] | null;
  } = $props();

  const ERRORS: Record<SaveErrorCode, string> = {
    signed_out: "Sign in to save.",
    rate_limited: "Too many saves; try again in a minute.",
    rejected: "Snipple can't save this link.",
    server_unreachable: "Couldn't reach Snipple.",
    server_error: "Something went wrong on the server. Try again.",
    unsupported_page: "This page can't be saved.",
  };

  const api = $derived(popupApi(server));
  let item = $state<ItemDetail | null>(null);
  let recent = $state<Schemas["ItemCard"][]>([]);

  const fetchRecent = async () => {
    try {
      const { data } = await api.GET("/v1/items", {
        params: { query: { limit: 3 } },
      });
      recent = data?.items ?? [];
    } catch {
      // keep what is shown
    }
  };

  const getItem = async (id: string): Promise<ItemDetail> => {
    const { data } = await api.GET("/v1/items/{id}", {
      params: { path: { id } },
    });
    if (!data) throw new Error("item not found");
    return data;
  };

  $effect(() => {
    if (save.phase !== "saved") return;
    let live = true;
    item = null;
    const itemId = save.itemId;
    const run = async () => {
      const first = fetchRecent();
      try {
        await pollItem(async (id) => {
          if (!live) throw new Error("closed");
          const d = await getItem(id);
          if (live) item = d;
          return d;
        }, itemId);
      } catch {
        return;
      }
      await first;
      if (live) await fetchRecent();
    };
    run().catch(() => null);
    return () => {
      live = false;
    };
  });

  const savedLine = (s: Extract<SaveState, { phase: "saved" }>) =>
    s.duplicate
      ? duplicateLine(s.savedAt)
      : s.requeued
        ? "Saving again"
        : statusLine(item?.status ?? "queued");
  const line = $derived(
    save.phase === "saved" ? savedLine(save) : "",
  );
  const byline = (a?: { name?: string; handle?: string }) =>
    a?.name ?? (a?.handle ? `@${a.handle}` : undefined);
</script>

<div class="flex flex-col gap-3">
  {#if save.phase === "saving"}
    <Card class="flex items-center gap-2">
      <Spinner />
      <p class="text-body">Saving…</p>
    </Card>
  {:else if save.phase === "error"}
    <Alert tone="error">{ERRORS[save.code]}</Alert>
  {:else}
    <Card class="flex flex-col gap-2">
      <p class="text-heading" role="status">{line}</p>
      {#if item?.status === "ready"}
        {#if item.title}<p class="text-label break-words">{item.title}</p>{/if}
        {#if item.summary}
          <p class="text-body break-words text-text-secondary">{item.summary}</p>
        {/if}
      {/if}
    </Card>
    {#if recent.length}
      <section class="flex flex-col gap-2" aria-label="Last 3 saves">
        <h2 class="text-caption text-text-secondary">Last 3 saves</h2>
        {#each recent as r (r.id)}
          {@const p = platformLabel(r.platform, platforms, server.baseUrl)}
          <button
            type="button"
            class="flex items-center gap-2 rounded-lg border border-line bg-surface-raised p-2 text-left focus-visible:outline-2 focus-visible:outline-focus-ring"
            onclick={() => openExternal(r.url)}
          >
            <img src={p.iconUrl} alt={p.name} class="size-5 shrink-0 rounded" />
            <span class="min-w-0">
              <span class="block truncate text-label">{r.title ?? r.url}</span>
              {#if byline(r.author)}
                <span class="block truncate text-caption text-text-secondary">
                  {byline(r.author)}
                </span>
              {/if}
            </span>
          </button>
        {/each}
      </section>
    {/if}
    <Button
      variant="outline"
      onclick={() => openExternal(server.config.web_app_url)}
    >
      Open Snipple
    </Button>
  {/if}
</div>
