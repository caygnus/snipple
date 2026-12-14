<script lang="ts">
  import { Button, Card, inputVariants } from "@snipple/ui";
  import type { Schemas } from "@snipple/api-client";
  import { wantsAudio } from "../lib/audio";
  import { clip, LIMITS } from "../lib/limits";
  import type { Capture } from "../lib/messages";
  import { platformLabel, type PlatformInfo } from "../lib/platforms";

  const PREVIEW_CHARS = 280;

  let {
    capture,
    baseUrl,
    platforms,
    collections,
    busy,
    onSave,
  }: {
    capture: Capture;
    baseUrl: string;
    platforms: PlatformInfo[] | null;
    collections: Schemas["Collection"][] | null;
    busy: boolean;
    onSave: (extra: { note?: string; collectionId?: string }) => void;
  } = $props();

  let note = $state("");
  let collectionId = $state("");

  const platform = $derived(
    platformLabel(capture.platform ?? "web", platforms, baseUrl),
  );
  const author = $derived(
    capture.author?.name ??
      (capture.author?.handle ? `@${capture.author.handle}` : undefined),
  );
  const text = $derived(clip(capture.text, PREVIEW_CHARS));
  const more = $derived((capture.text?.trim().length ?? 0) > PREVIEW_CHARS);

  const submit = (e: SubmitEvent) => {
    e.preventDefault();
    onSave({
      note: note.trim() || undefined,
      collectionId: collectionId || undefined,
    });
  };
</script>

<Card>
  <form class="flex flex-col gap-3" onsubmit={submit}>
    <div class="flex items-center gap-2 text-caption text-text-secondary">
      <img src={platform.iconUrl} alt="" class="size-5 rounded" />
      <span>{platform.name}</span>
    </div>
    <div class="flex flex-col gap-1">
      <p class="text-heading break-words">{capture.title ?? capture.url}</p>
      {#if author}
        <p class="text-caption text-text-secondary">{author}</p>
      {/if}
      {#if text}
        <p class="text-body break-words text-text-secondary">
          {text}{more ? "…" : ""}
        </p>
      {/if}
    </div>
    <p class="text-caption text-text-secondary">
      {wantsAudio(capture)
        ? "Audio: from this page"
        : "Audio: Snipple will fetch it"}
    </p>
    <label class="flex flex-col gap-1 text-label">
      Note
      <textarea
        class={[inputVariants(), "h-20 resize-none py-2 font-normal"]}
        maxlength={LIMITS.note}
        bind:value={note}
      ></textarea>
    </label>
    {#if collections?.length}
      <label class="flex flex-col gap-1 text-label">
        Folder
        <select class={inputVariants()} bind:value={collectionId}>
          <option value="">No folder</option>
          {#each collections as c (c.id)}
            <option value={c.id}>{c.name}</option>
          {/each}
        </select>
      </label>
    {/if}
    <Button type="submit" {busy} {@attach (el) => el.focus()}>Save</Button>
  </form>
</Card>
