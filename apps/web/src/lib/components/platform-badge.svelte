<script lang="ts">
  import { Link } from "@lucide/svelte";
  import { createQuery, skipToken } from "@tanstack/svelte-query";
  import { platformInfo, platformsQuery } from "#lib/platforms.ts";
  import { getRuntime } from "#lib/runtime.ts";

  let { slug }: { slug: string } = $props();

  const runtime = createQuery(() => ({
    queryKey: ["runtime"],
    queryFn: getRuntime,
    staleTime: Infinity,
  }));
  const platforms = createQuery(() =>
    runtime.data
      ? platformsQuery(runtime.data)
      : { queryKey: ["platforms"], queryFn: skipToken },
  );
  const info = $derived(
    platformInfo(platforms.data, slug, runtime.data?.serverUrl ?? ""),
  );
</script>

<span class="inline-flex items-center gap-1.5 text-caption text-text-secondary">
  {#if info.iconUrl}
    <img
      src={info.iconUrl}
      alt=""
      referrerpolicy="no-referrer"
      class="size-4"
    />
  {:else}
    <Link class="size-4" aria-hidden="true" />
  {/if}
  {info.name}
</span>
