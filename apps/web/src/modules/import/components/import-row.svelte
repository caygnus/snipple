<script lang="ts">
  import { createQuery } from "@tanstack/svelte-query";
  import type { components } from "@snipple/api-client";
  import PlatformBadge from "#lib/components/platform-badge.svelte";
  import { errorMessage, unwrap } from "#lib/api-error.ts";
  import { formatDate } from "#lib/format.ts";
  import type { Runtime } from "#lib/runtime.ts";
  import { STATUS_LABEL, doneLine, progressLine } from "../lib/copy.ts";
  import { importPollInterval } from "../lib/upload.ts";

  let {
    rt,
    value,
  }: { rt: Runtime; value: components["schemas"]["Import"] } = $props();

  const polled = createQuery(() => ({
    queryKey: ["import", value.id],
    queryFn: () =>
      unwrap(
        rt.api.GET("/v1/imports/{id}", { params: { path: { id: value.id } } }),
      ),
    initialData: value,
    staleTime: Infinity,
    retry: false,
    refetchInterval: (q) =>
      q.state.status === "error" ? false : importPollInterval(q.state.data),
  }));

  const imp = $derived(polled.data);
</script>

<article class="flex flex-col gap-1 rounded-xl border border-line bg-surface-raised p-3">
  <h3 class="text-heading break-words">{imp.filename}</h3>
  <p class="flex flex-wrap items-center gap-x-3 gap-y-1 text-caption text-text-secondary">
    <PlatformBadge slug={imp.platform} />
    <span>{imp.format}</span>
    <span>{STATUS_LABEL[imp.status]}</span>
    {#if imp.finished_at}
      <time datetime={imp.finished_at}>{formatDate(imp.finished_at)}</time>
    {/if}
  </p>
  {#if imp.status === "done"}
    <p>{doneLine(imp)}</p>
  {:else if imp.status !== "failed"}
    <p>{progressLine(imp)}</p>
  {/if}
  {#if imp.error}
    <p class="text-danger">{imp.error}</p>
  {/if}
  {#if polled.isError}
    <p class="text-danger">{errorMessage(polled.error)}</p>
  {/if}
</article>
