<script lang="ts">
  import { goto } from "$app/navigation";
  import { base } from "#lib/base.ts";
  import { page } from "$app/state";
  import { onMount } from "svelte";
  import { Alert, Button, Spinner } from "@snipple/ui";
  import { setSharing } from "#lib/analytics.ts";
  import { errorMessage } from "#lib/api-error.ts";
  import { getRuntime } from "#lib/runtime.ts";
  import { safeNext } from "#lib/safe-next.ts";
  import { callbackError } from "./lib/auth.ts";

  let message = $state<string | null>(null);

  onMount(async () => {
    const params = page.url.searchParams;
    message = callbackError(params);
    if (message) return;
    try {
      const rt = await getRuntime();
      setSharing(false);
      const code = params.get("code");
      const { error } = code
        ? await rt.supabase.auth.exchangeCodeForSession(code)
        : { error: { message: "missing code" } };
      if (error) {
        message = callbackError(params, error);
        return;
      }
      await goto(safeNext(params.get("next")), { replaceState: true });
    } catch (error_) {
      message = errorMessage(error_);
    }
  });
</script>

<svelte:head>
  <title>Signing you in · Snipple</title>
</svelte:head>

<main
  class="mx-auto flex min-h-dvh max-w-sm flex-col items-start justify-center gap-6 px-4"
>
  {#if message}
    <div class="w-full"><Alert tone="error">{message}</Alert></div>
    <Button href="{base}/sign-in">Back to sign-in</Button>
  {:else}
    <p class="flex items-center gap-2 text-body" role="status">
      <Spinner /> Signing you in
    </p>
  {/if}
</main>
