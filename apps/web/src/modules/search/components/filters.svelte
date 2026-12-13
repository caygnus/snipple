<script lang="ts">
  import { inputVariants } from "@snipple/ui";
  import type { components } from "@snipple/api-client";
  import PlatformBadge from "#lib/components/platform-badge.svelte";
  import { SEARCH_MODES,
    text, type SearchMode, type SearchState } from "../lib/params.ts";

  let {
    state,
    platforms,
    onchange,
  }: {
    state: SearchState;
    platforms: components["schemas"]["PlatformInfo"][];
    onchange: (next: SearchState) => void;
  } = $props();

  const slugs = $derived([
    ...new Set([...platforms.map((p) => p.slug), ...state.platforms]),
  ]);

  const togglePlatform = (slug: string, on: boolean) =>
    onchange({
      ...state,
      platforms: on
        ? [...state.platforms, slug]
        : state.platforms.filter((s) => s !== slug),
    });

</script>

<div class="flex flex-col gap-4">
  <label class="flex flex-col gap-1 text-label">
    Search by
    <select
      class={inputVariants()}
      value={state.mode ?? ""}
      onchange={(e) =>
        onchange({
          ...state,
          mode: SEARCH_MODES.find((m) => m.value === e.currentTarget.value)
            ?.value as SearchMode | undefined,
        })}
    >
      {#each SEARCH_MODES as m (m.label)}
        <option value={m.value ?? ""}>{m.label}</option>
      {/each}
    </select>
  </label>

  {#if slugs.length > 0}
    <fieldset class="flex flex-col gap-1">
      <legend class="text-label">Platform</legend>
      <div class="flex flex-wrap gap-x-4">
        {#each slugs as slug (slug)}
          <label class="flex min-h-11 items-center gap-2">
            <input
              type="checkbox"
              class="size-5"
              checked={state.platforms.includes(slug)}
              onchange={(e) => togglePlatform(slug, e.currentTarget.checked)}
            />
            <PlatformBadge {slug} />
          </label>
        {/each}
      </div>
    </fieldset>
  {/if}

  <div class="grid gap-4 sm:grid-cols-2">
    <label class="flex flex-col gap-1 text-label">
      Author
      <input
        type="text"
        class={inputVariants()}
        placeholder="Name or @handle"
        value={state.author ?? ""}
        onchange={(e) =>
          onchange({ ...state, author: text(e.currentTarget.value) })}
      />
    </label>
    <label class="flex flex-col gap-1 text-label">
      Tag
      <input
        type="text"
        class={inputVariants()}
        value={state.tag ?? ""}
        onchange={(e) =>
          onchange({ ...state, tag: text(e.currentTarget.value) })}
      />
    </label>
    <label class="flex flex-col gap-1 text-label">
      From
      <input
        type="date"
        class={inputVariants()}
        value={state.from ?? ""}
        onchange={(e) =>
          onchange({ ...state, from: text(e.currentTarget.value) })}
      />
    </label>
    <label class="flex flex-col gap-1 text-label">
      To
      <input
        type="date"
        class={inputVariants()}
        value={state.to ?? ""}
        onchange={(e) =>
          onchange({ ...state, to: text(e.currentTarget.value) })}
      />
    </label>
  </div>
</div>
