<script lang="ts">
  import {
    createMutation,
    createQuery,
    useQueryClient,
  } from "@tanstack/svelte-query";
  import type { components } from "@snipple/api-client";
  import { Alert, Button, inputVariants, Spinner } from "@snipple/ui";
  import { tap } from "#lib/analytics.ts";
  import { ApiError, errorMessage, unwrap } from "#lib/api-error.ts";
  import { platformsQuery } from "#lib/platforms.ts";
  import type { Runtime } from "#lib/runtime.ts";
  import ImportRow from "./components/import-row.svelte";
  import Rich from "./components/rich.svelte";
  import { copy } from "./lib/copy.ts";
  import {
    IMPORT_ACCEPT,
    MAX_IMPORT_BYTES,
    uploadErrorMessage,
    uploadImport,
  } from "./lib/upload.ts";

  type Import = components["schemas"]["Import"];

  let { rt }: { rt: Runtime } = $props();

  const client = useQueryClient();
  const platforms = createQuery(() => platformsQuery(rt));
  const imports = createQuery(() => ({
    queryKey: ["imports"],
    queryFn: async () => (await unwrap(rt.api.GET("/v1/imports"))) ?? [],
  }));

  let platform = $state("");
  let file = $state<File | undefined>();
  let fraction = $state(0);
  let tooBig = $state(false);
  let input = $state<HTMLInputElement | undefined>();

  const upload = createMutation(() => ({
    mutationFn: async (f: File) => {
      const { data } = await rt.supabase.auth.getSession();
      const token = data.session?.access_token;
      if (!token) throw new ApiError(401, "unauthorized", "Sign in again to upload.");
      fraction = 0;
      return uploadImport({
        serverUrl: rt.serverUrl,
        token,
        file: f,
        platform: platform || undefined,
        onProgress: (x) => (fraction = x),
      });
    },
    onSuccess: (created) => {
      client.setQueryData<Import[]>(["imports"], (old) => [created, ...(old ?? [])]);
      file = undefined;
      if (input) input.value = "";
    },
  }));

  const pick = (f: File | undefined) => {
    file = f;
    tooBig = f !== undefined && f.size > MAX_IMPORT_BYTES;
    upload.reset();
  };
</script>

<svelte:head>
  <title>Import · Snipple</title>
</svelte:head>

<div class="flex flex-col gap-6">
  <header class="flex flex-col gap-2">
    <h1 class="text-title">{copy.title}</h1>
    <p class="text-text-secondary">{copy.intro}</p>
  </header>

  <Alert tone="info"><Rich text={copy.instagramWarning} /></Alert>

  <form
    class="flex flex-col gap-4"
    onsubmit={(e) => {
      e.preventDefault();
      if (file && !tooBig) {
        tap("import_upload");
        upload.mutate(file);
      }
    }}
  >
    <label class="flex flex-col gap-1 text-label">
      Platform
      <select class={inputVariants()} bind:value={platform}>
        <option value="">Detect automatically</option>
        {#each platforms.data ?? [] as p (p.slug)}
          <option value={p.slug}>{p.name}</option>
        {/each}
      </select>
    </label>

    <label class="flex flex-col gap-1 text-label">
      Export file
      <input
        bind:this={input}
        type="file"
        accept={IMPORT_ACCEPT}
        class={[inputVariants(), "py-2.5"]}
        onchange={(e) => pick(e.currentTarget.files?.[0])}
      />
    </label>

    {#if tooBig}
      <Alert tone="error">{uploadErrorMessage(413)}</Alert>
    {/if}
    {#if upload.isError}
      <Alert tone="error">{upload.error instanceof ApiError ? upload.error.message : errorMessage(upload.error)}</Alert>
    {/if}

    {#if upload.isPending}
      <progress
        class="h-2 w-full appearance-none overflow-hidden rounded-full [&::-moz-progress-bar]:bg-text-primary [&::-webkit-progress-bar]:bg-line [&::-webkit-progress-value]:bg-text-primary"
        value={fraction}
        max="1"
        aria-label="Upload progress"
      ></progress>
    {/if}

    <Button type="submit" busy={upload.isPending} disabled={!file || tooBig}>
      Upload
    </Button>
  </form>

  {#if imports.isError}
    <Alert tone="error">{errorMessage(imports.error)}</Alert>
  {:else if imports.isPending}
    <Spinner />
  {:else if imports.data.length > 0}
    <ul class="flex flex-col gap-3">
      {#each imports.data as i (i.id)}
        <li><ImportRow {rt} value={i} /></li>
      {/each}
    </ul>
  {/if}

  <section class="flex flex-col gap-3">
    <h2 class="text-heading">How it works</h2>
    <p>{copy.howItWorks}</p>
    {#each copy.platforms as p (p.slug)}
      <details class="rounded-lg border border-line bg-surface-raised p-3">
        <summary class="flex min-h-11 cursor-pointer items-center text-label">{p.name}</summary>
        <p><Rich text={p.steps} /></p>
        {#if p.slug === "instagram"}
          <p class="mt-2 text-text-secondary">{copy.instagramPace}</p>
        {/if}
      </details>
    {/each}
    <p class="text-text-secondary"><Rich text={copy.otherApps} /></p>
  </section>
</div>
