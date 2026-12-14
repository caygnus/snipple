<script lang="ts">
  import { goto } from "$app/navigation";
  import { page } from "$app/state";
  import { Alert, Button, Card, Spinner } from "@snipple/ui";
  import { tap } from "#lib/analytics.ts";
  import type { Runtime } from "#lib/runtime.ts";
  import { signOut } from "#lib/sign-out.ts";
  import {
    authorizationId,
    consentView,
    decide,
    getDetails,
    safeRedirect,
    type AuthorizationDetails,
  } from "./lib/consent.ts";

  let { rt }: { rt: Runtime } = $props();

  const EXPIRED =
    "This request has expired. Start the connection again from your AI app.";

  const id = $derived(authorizationId(page.url.searchParams));

  let details = $state<AuthorizationDetails | null>(null);
  let failed = $state(false);
  let busy = $state<"allow" | "deny" | null>(null);
  let failure = $state<string | null>(null);

  const view = $derived(details ? consentView(details) : null);

  $effect(() => {
    if (!id) return;
    const current = id;
    getDetails(rt, current).then(
      (d) => {
        if (current !== id) return;
        if (d.redirect_url) {
          try {
            location.assign(safeRedirect(d.redirect_url));
          } catch {
            failed = true;
          }
          return;
        }
        details = d;
      },
      () => {
        failed = true;
      },
    );
  });

  const choose = async (approve: boolean) => {
    if (!id) return;
    busy = approve ? "allow" : "deny";
    tap(approve ? "consent_allow" : "consent_deny");
    failure = null;
    try {
      location.assign(await decide(rt, id, approve));
    } catch {
      failure = "Couldn't send your answer. Try again.";
      busy = null;
    }
  };

  const leave = async () => {
    await signOut();
    await goto(
      `/sign-in?next=${encodeURIComponent(page.url.pathname + page.url.search)}`,
    );
  };
</script>

<svelte:head>
  <title>Connect an app · Snipple</title>
</svelte:head>

<main class="mx-auto flex min-h-dvh max-w-sm flex-col justify-center gap-6 px-4 py-8">
  <p class="text-heading">Snipple</p>

  {#if !id || failed}
    <Alert tone="error">{EXPIRED}</Alert>
  {:else if view && details && !view.alreadyApproved}
    <Card class="flex flex-col gap-6">
      <div class="flex flex-col gap-2">
        <h1 class="text-title">
          <strong>{view.clientName}</strong> wants to search and read your saves.
        </h1>
        <p class="text-text-secondary">
          It will send you back to <strong class="break-all text-text-primary"
            >{view.redirectHost}</strong
          >.
        </p>
      </div>

      <div class="flex flex-col gap-2">
        <p class="text-label">This lets it:</p>
        <ul class="list-disc pl-5">
          {#each view.scopes as scope (scope)}
            <li>{scope}</li>
          {/each}
        </ul>
        <p class="text-text-secondary">It can't change or delete anything.</p>
      </div>

      {#if failure}
        <Alert tone="error">{failure}</Alert>
      {/if}

      <div class="flex flex-col gap-3">
        <Button
          busy={busy === "allow"}
          disabled={busy !== null}
          onclick={() => choose(true)}
        >
          Allow
        </Button>
        <Button
          variant="outline"
          busy={busy === "deny"}
          disabled={busy !== null}
          onclick={() => choose(false)}
        >
          Deny
        </Button>
      </div>
    </Card>

    <p class="text-caption text-text-secondary">
      Signed in as {details.user?.email ?? "your account"}. Not you?
      <button class="underline" onclick={leave}>Sign out</button>
    </p>
  {:else}
    <Spinner />
  {/if}
</main>
