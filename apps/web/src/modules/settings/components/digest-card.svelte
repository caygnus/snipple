<script lang="ts">
  import { Card, inputVariants } from "@snipple/ui";
  import type { Me } from "#lib/me.ts";
  import { DAYS, hourLabel, switchClass } from "../lib/settings.ts";

  let {
    me,
    save,
  }: {
    me: Me;
    save: (digest: Partial<Me["digest"]>) => Promise<unknown>;
  } = $props();

  const hours = Array.from({ length: 24 }, (_, h) => h);

  const change = (patch: Partial<Me["digest"]>, revert: () => void) => {
    save(patch).catch(revert);
  };
</script>

<Card class="flex flex-col gap-4">
  <h2 class="text-heading">Weekly digest</h2>
  <label class="flex min-h-12 items-center justify-between gap-4">
    <span>Send me a weekly digest</span>
    <input
      type="checkbox"
      role="switch"
      class={switchClass}
      checked={me.digest.enabled}
      onchange={(e) =>
        change({ enabled: e.currentTarget.checked }, () => {
          e.currentTarget.checked = me.digest.enabled;
        })}
    />
  </label>
  <div class="grid grid-cols-2 gap-3">
    <label class="flex flex-col gap-1">
      <span class="text-label">Day</span>
      <select
        class={inputVariants()}
        disabled={!me.digest.enabled}
        value={me.digest.day}
        onchange={(e) =>
          change({ day: Number(e.currentTarget.value) }, () => {
            e.currentTarget.value = String(me.digest.day);
          })}
      >
        {#each DAYS as name, d (d)}
          <option value={d}>{name}</option>
        {/each}
      </select>
    </label>
    <label class="flex flex-col gap-1">
      <span class="text-label">Time</span>
      <select
        class={inputVariants()}
        disabled={!me.digest.enabled}
        value={me.digest.hour}
        onchange={(e) =>
          change({ hour: Number(e.currentTarget.value) }, () => {
            e.currentTarget.value = String(me.digest.hour);
          })}
      >
        {#each hours as h (h)}
          <option value={h}>{hourLabel(h)}</option>
        {/each}
      </select>
    </label>
  </div>
  <p class="text-caption text-text-secondary">
    The web app has no notifications. Your digest goes to Telegram and the
    Android app.{#if !me.telegram_linked}
      Link Telegram below to get it here.{/if}
  </p>
</Card>
