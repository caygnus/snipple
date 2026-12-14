<script lang="ts">
  import { base } from "#lib/base.ts";
  import { page } from "$app/state";
  import { Alert, Button } from "@snipple/ui";
</script>

<main
  class="mx-auto flex min-h-dvh max-w-sm flex-col items-start justify-center gap-6 px-4"
>
  {#if page.status === 404}
    <h1 class="text-title">This page doesn't exist.</h1>
    <Button href="{base}/">Go to Snipple</Button>
  {:else}
    <div class="w-full">
      <Alert tone="error">{page.error?.message}</Alert>
    </div>
    <Button onclick={() => location.reload()}>Try again</Button>
  {/if}
</main>
