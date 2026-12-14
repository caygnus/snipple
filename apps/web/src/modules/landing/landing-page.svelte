<script lang="ts">
  import { Search } from "@lucide/svelte";
  import { buttonVariants } from "@snipple/ui";
  import { base } from "#lib/base.ts";
  import { LANDING_COPY as copy } from "./lib/landing.ts";

  let { playHref }: { playHref: string | undefined } = $props();
</script>

<svelte:head>
  <title>Snipple: {copy.line}</title>
  <meta name="description" content={copy.explanation} />
</svelte:head>

<main class="mx-auto flex min-h-dvh w-full max-w-2xl flex-col gap-12 px-4 py-6">
  <header class="flex items-center justify-between">
    <p class="text-heading">Snipple</p>
    <a
      href="{base}/sign-in"
      class="inline-flex min-h-12 items-center px-2 text-label text-text-secondary underline underline-offset-4 hover:text-text-primary"
    >
      {copy.signIn}
    </a>
  </header>

  <section class="flex flex-col items-start gap-4">
    <h1 class="text-display">{copy.line}</h1>
    <p class="text-heading text-text-secondary">{copy.explanation}</p>
    {#if playHref}
      <a
        href={playHref}
        target="_blank"
        rel="noopener noreferrer"
        class={buttonVariants({ size: "lg" })}
      >
        {copy.play}
      </a>
    {/if}
  </section>

  <div
    role="group"
    class="flex flex-col gap-4"
    aria-label="Example: a search and the line it found"
  >
    <p
      class="flex items-center gap-2 self-start rounded-full border border-line bg-surface-raised px-4 py-3 text-body"
    >
      <Search class="size-5 shrink-0 text-text-secondary" aria-hidden="true" />
      {copy.quote.search}
    </p>
    <blockquote
      class="m-0 rounded-2xl border border-line bg-surface-raised p-4 sm:p-6"
    >
      <p class="font-quote text-[1.4375rem]/[1.875rem] italic">
        “{#each copy.quote.parts as part, i (i)}{#if "mark" in part}<mark
              class="rounded-sm bg-highlight-bg px-[3px] text-highlight-text [box-decoration-break:clone]"
              >{part.text}</mark
            >{:else}{part.text}{/if}{/each}”
      </p>
      <p class="mt-3 text-caption text-text-secondary">{copy.quote.when}</p>
    </blockquote>
  </div>

  <ol class="flex list-none flex-col gap-6 p-0">
    {#each copy.steps as step (step.title)}
      <li class="flex flex-col gap-1">
        <h2 class="text-heading">{step.title}</h2>
        <p class="text-text-secondary">{step.text}</p>
      </li>
    {/each}
  </ol>

  <footer class="mt-auto flex flex-col gap-1 border-t border-line pt-6">
    <h2 class="text-label">{copy.openSource.title}</h2>
    <p class="text-caption text-text-secondary">
      {copy.openSource.text}<a
        href={copy.openSource.href}
        rel="noopener noreferrer"
        class="text-text-primary underline underline-offset-4"
        >{copy.openSource.linkText}</a
      >.
    </p>
  </footer>
</main>
