<script lang="ts">
  import { createMutation, useQueryClient } from "@tanstack/svelte-query";
  import { page } from "$app/state";
  import { Alert, Button, Card } from "@snipple/ui";
  import { tap } from "#lib/analytics.ts";
  import { ApiError, errorMessage, unwrap } from "#lib/api-error.ts";
  import type { Me } from "#lib/me.ts";
  import type { Runtime } from "#lib/runtime.ts";
  import { billingView } from "../lib/billing.ts";

  let { rt, me }: { rt: Runtime; me: Me } = $props();

  const client = useQueryClient();
  const view = $derived(billingView(me, rt.config));
  const returned = $derived(page.url.searchParams.get("billing") === "return");

  $effect(() => {
    if (returned)
      client.invalidateQueries({ queryKey: ["me"] }).catch(() => null);
  });

  const go = createMutation(() => ({
    mutationFn: async () => {
      tap(view?.action === "manage" ? "manage_subscription" : "upgrade");
      const url = (
        await unwrap(
          view?.action === "manage"
            ? rt.api.POST("/v1/billing/portal")
            : rt.api.POST("/v1/billing/checkout"),
        )
      ).url;
      location.assign(url);
    },
  }));

  const hidden = $derived(
    go.error instanceof ApiError &&
      go.error.status === 404 &&
      go.error.code === "billing_disabled",
  );
  const failure = $derived.by(() => {
    const e = go.error;
    if (!e || hidden) return null;
    if (e instanceof ApiError && e.status === 409) {
      if (e.code === "no_customer") return "No subscription found for this account.";
      if (e.code === "upgrade_unavailable") return "Paid plan coming soon.";
    }
    return errorMessage(e);
  });
</script>

{#if view && !hidden}
  <Card class="flex flex-col gap-3">
    <h2 class="text-heading">Plan</h2>
    {#if returned}
      <Alert tone="info">Your plan updates within a minute of payment.</Alert>
    {/if}
    <p>{view.plan}</p>
    {#if failure}<Alert tone="error">{failure}</Alert>{/if}
    <div>
      {#if view.action === "coming_soon"}
        <Button variant="outline" disabled>Paid plan coming soon</Button>
      {:else}
        <Button
          variant={view.action === "upgrade" ? "primary" : "outline"}
          busy={go.isPending}
          onclick={() => go.mutate()}
        >
          {view.action === "upgrade" ? "Upgrade" : "Manage subscription"}
        </Button>
      {/if}
    </div>
  </Card>
{/if}
