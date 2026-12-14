<script lang="ts">
  import {
    createMutation,
    createQuery,
    useQueryClient,
  } from "@tanstack/svelte-query";
  import type { components } from "@snipple/api-client";
  import { Alert, Button, Card, buttonVariants } from "@snipple/ui";
  import { tap } from "#lib/analytics.ts";
  import { errorMessage, unwrap } from "#lib/api-error.ts";
  import { meQuery, type Me } from "#lib/me.ts";
  import type { Runtime } from "#lib/runtime.ts";
  import { safeHref } from "#lib/safe-href.ts";
  import { telegramPollInterval } from "../lib/settings.ts";

  let { rt, me, bot }: { rt: Runtime; me: Me; bot: string } = $props();

  const client = useQueryClient();
  let code = $state<components["schemas"]["TelegramLinkCode"] | null>(null);
  let confirming = $state(false);

  createQuery(() => ({
    ...meQuery(rt),
    refetchInterval: telegramPollInterval(code, me.telegram_linked, Date.now()),
  }));

  const link = createMutation(() => ({
    mutationFn: () => {
      tap("telegram_link");
      return unwrap(rt.api.POST("/v1/telegram/link-code"));
    },
    onSuccess: (c) => (code = c),
  }));

  const unlink = createMutation(() => ({
    mutationFn: () => unwrap(rt.api.DELETE("/v1/telegram/link")),
    onSuccess: async () => {
      confirming = false;
      code = null;
      await client.invalidateQueries({ queryKey: ["me"] });
    },
  }));

  const deepLink = $derived(safeHref(code?.deep_link));
  const expires = $derived(
    code &&
      new Intl.DateTimeFormat(undefined, { timeStyle: "short" }).format(
        new Date(code.expires_at),
      ),
  );
</script>

<Card class="flex flex-col gap-4">
  <h2 class="text-heading">Telegram</h2>
  {#if me.telegram_linked}
    <div class="flex items-center justify-between gap-4">
      <span>Linked</span>
      {#if !confirming}
        <Button variant="outline" onclick={() => (confirming = true)}>Unlink</Button>
      {/if}
    </div>
    {#if confirming}
      <div class="flex flex-col gap-3" role="group" aria-label="Unlink Telegram">
        <p>Unlink Telegram? Your digest stops going there.</p>
        <div class="flex gap-3">
          <Button variant="danger" busy={unlink.isPending} onclick={() => unlink.mutate()}>
            Unlink
          </Button>
          <Button variant="outline" onclick={() => (confirming = false)}>Cancel</Button>
        </div>
      </div>
    {/if}
    {#if unlink.error}<Alert tone="error">{errorMessage(unlink.error)}</Alert>{/if}
  {:else}
    <p class="text-text-secondary">Get your digest, and save from your chats, on Telegram.</p>
    {#if code}
      <div class="flex flex-col gap-3">
        <code class="w-fit rounded-lg border border-line bg-surface-page px-3 py-2 text-heading">
          {code.code}
        </code>
        {#if deepLink}
          <div>
            <a href={deepLink} target="_blank" rel="noopener noreferrer" class={buttonVariants()}>
              Open Telegram
            </a>
          </div>
        {/if}
        <p class="text-caption text-text-secondary">
          Or send /start {code.code} to @{bot}. Expires at {expires}.
        </p>
      </div>
    {/if}
    {#if link.error}<Alert tone="error">{errorMessage(link.error)}</Alert>{/if}
    <div>
      <Button variant={code ? "outline" : "primary"} busy={link.isPending} onclick={() => link.mutate()}>
        {code ? "Get a new code" : "Link Telegram"}
      </Button>
    </div>
  {/if}
</Card>
