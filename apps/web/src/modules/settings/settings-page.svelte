<script lang="ts">
  import {
    createMutation,
    createQuery,
    useQueryClient,
  } from "@tanstack/svelte-query";
  import { Alert, Button, Card, Spinner, inputVariants } from "@snipple/ui";
  import { setSharing } from "#lib/analytics.ts";
  import { ApiError, errorMessage } from "#lib/api-error.ts";
  import { base } from "#lib/base.ts";
  import { meQuery, updateMe, type Me } from "#lib/me.ts";
  import type { Runtime } from "#lib/runtime.ts";
  import ExportButtons from "#lib/components/export-buttons.svelte";
  import BillingCard from "./components/billing-card.svelte";
  import DigestCard from "./components/digest-card.svelte";
  import TelegramCard from "./components/telegram-card.svelte";
  import {
    browserTimezone,
    switchClass,
    timezoneOptions,
    usageRows,
  } from "./lib/settings.ts";

  let { rt }: { rt: Runtime } = $props();

  const client = useQueryClient();
  const me = createQuery(() => meQuery(rt));

  const update = createMutation(() => ({
    mutationFn: (patch: Parameters<typeof updateMe>[1]) => updateMe(rt, patch),
    onSuccess: (next: Me) => client.setQueryData(["me"], next),
  }));

  const here = browserTimezone();
  const zones = $derived(me.data && timezoneOptions(me.data.timezone));
  const updateError = $derived(
    update.error instanceof ApiError && update.error.status === 422
      ? "That timezone isn't recognised."
      : update.error && errorMessage(update.error),
  );
</script>

<svelte:head>
  <title>Settings · Snipple</title>
</svelte:head>

{#if me.isPending}
  <Spinner />
{:else if me.error}
  <Alert tone="error">{errorMessage(me.error)}</Alert>
{:else if me.data}
  {@const data = me.data}
  <div class="flex flex-col gap-4">
    <h1 class="text-title">Settings</h1>
    {#if updateError}<Alert tone="error">{updateError}</Alert>{/if}

    <Card class="flex flex-col gap-3">
      <label class="flex flex-col gap-1">
        <span class="text-heading">Timezone</span>
        <select
          class={inputVariants()}
          value={data.timezone}
          onchange={(e) =>
            update.mutateAsync({ timezone: e.currentTarget.value }).catch(() => {
              e.currentTarget.value = data.timezone;
            })}
        >
          {#each zones ?? [] as zone (zone)}
            <option value={zone}>{zone}</option>
          {/each}
        </select>
      </label>
      {#if data.timezone !== here}
        <div>
          <Button variant="outline" onclick={() => update.mutate({ timezone: here })}>
            Use {here}
          </Button>
        </div>
      {/if}
    </Card>

    <DigestCard me={data} save={(digest) => update.mutateAsync({ digest })} />

    {#if rt.config.telegram_bot_username}
      <TelegramCard {rt} me={data} bot={rt.config.telegram_bot_username} />
    {/if}

    <Card class="flex flex-col gap-4">
      <h2 class="text-heading">Folders</h2>
      <label class="flex min-h-12 items-center justify-between gap-4">
        <span>Auto-file new saves into folders</span>
        <input
          type="checkbox"
          role="switch"
          class={switchClass}
          checked={data.auto_file}
          onchange={(e) =>
            update.mutateAsync({ auto_file: e.currentTarget.checked }).catch(() => {
              e.currentTarget.checked = data.auto_file;
            })}
        />
      </label>
    </Card>

    <Card class="flex flex-col gap-3">
      <h2 class="text-heading">Usage this month</h2>
      <dl class="flex flex-col gap-2">
        {#each usageRows(data.usage) as row (row.label)}
          <div class="flex justify-between gap-4">
            <dt class="text-text-secondary">{row.label}</dt>
            <dd>{row.text}</dd>
          </div>
        {/each}
      </dl>
      {#if rt.config.posthog_key}
        <label class="flex min-h-12 items-center justify-between gap-4">
          <span class="flex flex-col">
            <span>Share usage data</span>
            <span class="text-caption text-text-secondary">
              Anonymous page views, taps and errors help us fix Snipple. Nothing you save or search is sent.
            </span>
          </span>
          <input
            type="checkbox"
            role="switch"
            class={switchClass}
            checked={data.share_usage_data}
            onchange={(e) =>
              update
                .mutateAsync({ share_usage_data: e.currentTarget.checked })
                .then((next) => setSharing(next.share_usage_data))
                .catch(() => {
                  e.currentTarget.checked = data.share_usage_data;
                })}
          />
        </label>
      {/if}
    </Card>

    <BillingCard {rt} me={data} />

    <Card class="flex flex-col gap-3">
      <h2 class="text-heading">Your data</h2>
      <p class="text-text-secondary">Everything you saved, in one file.</p>
      <ExportButtons {rt} />
    </Card>

    <p class="flex flex-wrap gap-x-4 text-caption">
      <a href="{base}/delete-account" class="inline-flex min-h-11 items-center underline">
        Download or delete your data
      </a>
      <a href="{base}/privacy" class="inline-flex min-h-11 items-center underline">Privacy</a>
    </p>
  </div>
{/if}
